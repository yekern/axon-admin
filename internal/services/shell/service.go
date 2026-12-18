// Package shell 提供管理后台壳所需数据：工作台总览。
package shell

import (
	"context"
	"time"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// TrendPoint / 统计结构对应首页工作台 dashboard/overview。
type TrendPoint struct {
	Date string `json:"date"`
	Cnt  int64  `json:"cnt"`
}

// UserStat 是后台用户规模统计。
type UserStat struct {
	Total     int64 `json:"total"`
	Today     int64 `json:"today"`
	Yesterday int64 `json:"yesterday"`
}

// JobStat 是定时任务概况。
type JobStat struct {
	Enabled int64 `json:"enabled"`
	Failed  int64 `json:"failed"`
}

// AttachStat 是附件概况。
type AttachStat struct {
	Total     int64 `json:"total"`
	TotalSize int64 `json:"total_size"`
}

// AuditStat 是操作审计概况。
type AuditStat struct {
	Today     int64 `json:"today"`
	Yesterday int64 `json:"yesterday"`
	Failed    int64 `json:"failed"`
}

// LatestLog 是最近操作日志项。
type LatestLog struct {
	Module    string `json:"module"`
	Action    string `json:"action"`
	Method    string `json:"method"`
	Username  string `json:"username"`
	Success   string `json:"success"`
	CreatedAt int64  `json:"created_at"`
}

// Overview 是工作台总览。
type Overview struct {
	Users       UserStat     `json:"users"`
	Jobs        JobStat      `json:"jobs"`
	Attachments AttachStat   `json:"attachments"`
	Audit       AuditStat    `json:"audit"`
	Trend       []TrendPoint `json:"trend"`
	LogTrend    []TrendPoint `json:"log_trend"`
	FailTrend   []TrendPoint `json:"fail_trend"`
	LatestLogs  []LatestLog  `json:"latest_logs"`
}

// Service 提供后台壳所需数据。
type Service struct {
	app         *axon.Application
	users       *repositories.AdminUserRepository
	attachments *repositories.SysAttachmentRepository
	audit       *repositories.AdminAuditLogRepository
	cronTasks   *repositories.AdminCronTaskRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:         app,
		users:       repositories.NewAdminUserRepository(app),
		attachments: repositories.NewSysAttachmentRepository(app),
		audit:       repositories.NewAdminAuditLogRepository(app),
		cronTasks:   repositories.NewAdminCronTaskRepository(app),
	}
}

// Overview 返回工作台总览。
func (s *Service) Overview(ctx context.Context, identity *support.Identity) (*Overview, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	total, err := s.users.Count(ctx)
	if err != nil {
		return nil, shared.Internal(err)
	}
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startDay := todayStart.AddDate(0, 0, -13)

	var users []models.AdminUser
	if err := s.users.Find(ctx, &users, "created_at >= ?", startDay); err != nil {
		return nil, shared.Internal(err)
	}
	var logs []models.AdminAuditLog
	if err := s.audit.DB().WithContext(ctx).Where("created_at >= ?", startDay).Find(&logs).Error; err != nil {
		return nil, shared.Internal(err)
	}
	series := buildDashboardSeries(now, users, logs)
	var jobs JobStat
	if s.cronTasks != nil && s.cronTasks.DB() != nil {
		db := s.cronTasks.DB().WithContext(ctx).Model(&models.AdminCronTask{})
		if err := db.Where("status = ?", models.AdminStatusEnabled).Count(&jobs.Enabled).Error; err != nil {
			return nil, shared.Internal(err)
		}
		if err := s.cronTasks.DB().WithContext(ctx).Model(&models.AdminCronTask{}).
			Where("last_result = ?", "fail").Count(&jobs.Failed).Error; err != nil {
			return nil, shared.Internal(err)
		}
	}

	attachTotal, err := s.attachments.Count(ctx)
	if err != nil {
		return nil, shared.Internal(err)
	}
	var attachSize int64
	if err := s.attachments.DB().WithContext(ctx).Model(&models.SysAttachment{}).
		Select("COALESCE(SUM(size), 0)").Scan(&attachSize).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var latest []models.AdminAuditLog
	if err := s.audit.DB().WithContext(ctx).Order("created_at DESC, id DESC").Limit(5).Find(&latest).Error; err != nil {
		return nil, shared.Internal(err)
	}
	latestLogs := make([]LatestLog, 0, len(latest))
	for i := range latest {
		latestLogs = append(latestLogs, LatestLog{
			Module: latest[i].Module, Action: latest[i].Action, Method: latest[i].Method,
			Username: latest[i].Username, Success: latest[i].Success, CreatedAt: latest[i].CreatedAt.Unix(),
		})
	}
	return &Overview{
		Users: UserStat{
			Total:     total,
			Today:     series.usersToday,
			Yesterday: series.usersYesterday,
		},
		Jobs:        jobs,
		Attachments: AttachStat{Total: attachTotal, TotalSize: attachSize},
		Audit:       AuditStat{Today: series.auditToday, Yesterday: series.auditYesterday, Failed: series.todayFailed},
		Trend:       series.userTrend,
		LogTrend:    series.logTrend,
		FailTrend:   series.failTrend,
		LatestLogs:  latestLogs,
	}, nil
}

type dashboardSeries struct {
	usersToday, usersYesterday int64
	auditToday, auditYesterday int64
	todayFailed                int64
	userTrend                  []TrendPoint
	logTrend                   []TrendPoint
	failTrend                  []TrendPoint
}

func buildDashboardSeries(now time.Time, users []models.AdminUser, logs []models.AdminAuditLog) dashboardSeries {
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	yesterdayStart := todayStart.AddDate(0, 0, -1)
	startDay := todayStart.AddDate(0, 0, -13)
	dayKey := func(t time.Time) string { return t.In(loc).Format("2006-01-02") }
	todayKey := dayKey(todayStart)

	userCounts := make(map[string]int64)
	for i := range users {
		userCounts[dayKey(users[i].CreatedAt)]++
	}
	logCounts := make(map[string]int64)
	failCounts := make(map[string]int64)
	var todayFailed int64
	for i := range logs {
		k := dayKey(logs[i].CreatedAt)
		logCounts[k]++
		if logs[i].Success == "N" {
			failCounts[k]++
			if k == todayKey {
				todayFailed++
			}
		}
	}
	userTrend := make([]TrendPoint, 0, 14)
	logTrend := make([]TrendPoint, 0, 14)
	failTrend := make([]TrendPoint, 0, 14)
	for i := range 14 {
		day := startDay.AddDate(0, 0, i)
		label := day.Format("01-02")
		userTrend = append(userTrend, TrendPoint{Date: label, Cnt: userCounts[dayKey(day)]})
		logTrend = append(logTrend, TrendPoint{Date: label, Cnt: logCounts[dayKey(day)]})
		failTrend = append(failTrend, TrendPoint{Date: label, Cnt: failCounts[dayKey(day)]})
	}
	return dashboardSeries{
		usersToday:     userCounts[todayKey],
		usersYesterday: userCounts[dayKey(yesterdayStart)],
		auditToday:     logCounts[todayKey],
		auditYesterday: logCounts[dayKey(yesterdayStart)],
		todayFailed:    todayFailed,
		userTrend:      userTrend,
		logTrend:       logTrend,
		failTrend:      failTrend,
	}
}
