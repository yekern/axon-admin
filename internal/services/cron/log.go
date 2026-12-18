// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
)

// LogPage 返回执行日志分页列表。
func (s *Service) LogPage(ctx context.Context, identity *support.Identity, q LogQuery) (*database.ListResult[LogItem], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	build := func() *gorm.DB {
		db := s.logs.DB().WithContext(ctx).Model(&models.AdminCronLog{})
		if q.TaskId > 0 {
			db = db.Where("task_id = ?", q.TaskId)
		}
		if strings.TrimSpace(q.TaskName) != "" {
			db = db.Where("task_name LIKE ?", "%"+strings.TrimSpace(q.TaskName)+"%")
		}
		if strings.TrimSpace(q.Status) != "" {
			db = db.Where("status = ?", strings.TrimSpace(q.Status))
		}
		return db
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.AdminCronLog
	if err := build().Order("started_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]LogItem, 0, len(rows))
	for i := range rows {
		items = append(items, logItem(&rows[i]))
	}
	return &database.ListResult[LogItem]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func logItem(m *models.AdminCronLog) LogItem {
	return LogItem{
		ID:          strconv.FormatUint(m.ID, 10),
		TaskId:      strconv.FormatUint(m.TaskId, 10),
		TaskName:    m.TaskName,
		TraceId:     m.TraceId,
		TriggerType: m.TriggerType,
		Status:      m.Status,
		HttpCode:    m.HttpCode,
		Error:       m.Error,
		CostMs:      m.CostMs,
		StartedAt:   m.StartedAt,
		FinishedAt:  m.FinishedAt,
	}
}
