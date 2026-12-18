// Package audit 提供管理后台操作与登录审计日志查询/导出。
package audit

import (
	"context"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/xlsx"
)

// Service 负责审计日志查询与导出。
type Service struct {
	app  *axon.Application
	logs *repositories.AdminAuditLogRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, logs: repositories.NewAdminAuditLogRepository(app)}
}

var loginAuditPaths = []string{"/admin/api/auth/login", "/admin/api/auth/2fa/login", "/admin/api/auth/2fa/bind/activate"}

func (s *Service) loadAccess(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.logs.DB(), s.app.Cache(), identity)
}

func hasAuditPermission(access *rbac.Access, code string) bool {
	if access == nil {
		return false
	}
	if access.IsSuper {
		return true
	}
	for _, p := range access.PermissionCodes {
		if p == code {
			return true
		}
	}
	return false
}

func (s *Service) query(ctx context.Context, q Query, forceLogin bool) *gorm.DB {
	db := s.logs.DB().WithContext(ctx).Model(&models.AdminAuditLog{})
	if forceLogin {
		db = db.Where("module = ? AND path IN ?", "auth", loginAuditPaths)
	} else {
		if v := trim(q.Module); v != "" {
			db = db.Where("module = ?", v)
		}
		if v := trim(q.Path); v != "" {
			db = db.Where("path = ?", v)
		}
		if v := trim(q.Action); v != "" {
			db = db.Where("action LIKE ?", "%"+v+"%")
		}
	}
	if v := trim(q.Username); v != "" {
		db = db.Where("username LIKE ?", "%"+v+"%")
	}
	if q.Success == "Y" || q.Success == "N" {
		db = db.Where("success = ?", q.Success)
	}
	if q.StartAt > 0 {
		db = db.Where("created_at >= ?", time.Unix(q.StartAt, 0))
	}
	if q.EndAt > 0 {
		db = db.Where("created_at <= ?", time.Unix(q.EndAt, 0))
	}
	return db
}

// List 分页查询审计日志。
func (s *Service) List(ctx context.Context, identity *support.Identity, q Query) (*database.ListResult[Item], *axonhttp.Error) {
	access, aerr := s.loadAccess(ctx, identity)
	if aerr != nil {
		return nil, aerr
	}
	forceLogin := q.LoginOnly || !hasAuditPermission(access, "audit:log:list")
	page, pageSize := pagination.Normalize(q.Query)
	var total int64
	if err := s.query(ctx, q, forceLogin).Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.AdminAuditLog
	if err := s.query(ctx, q, forceLogin).Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		items = append(items, itemFromModel(&rows[i]))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Modules 返回出现过日志记录的模块列表。
func (s *Service) Modules(ctx context.Context, identity *support.Identity) ([]string, *axonhttp.Error) {
	access, aerr := s.loadAccess(ctx, identity)
	if aerr != nil {
		return nil, aerr
	}
	if !hasAuditPermission(access, "audit:log:list") {
		return []string{}, nil
	}
	mods := make([]string, 0)
	if err := s.logs.DB().WithContext(ctx).Model(&models.AdminAuditLog{}).
		Where("module <> ''").Distinct().Order("module ASC").Pluck("module", &mods).Error; err != nil {
		return nil, shared.Internal(err)
	}
	return mods, nil
}

// Export 导出审计日志 xlsx;loginOnly=true 时强制限定登录路径。
func (s *Service) Export(ctx context.Context, identity *support.Identity, q Query, loginOnly bool) ([]byte, string, *axonhttp.Error) {
	if _, aerr := s.loadAccess(ctx, identity); aerr != nil {
		return nil, "", aerr
	}
	var rows []models.AdminAuditLog
	if err := s.query(ctx, q, loginOnly).Order("created_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, "", shared.Internal(err)
	}
	headers := []string{"时间", "操作人", "模块", "操作", "结果", "业务码", "耗时(ms)", "IP", "归属地", "方法", "路径", "浏览器", "操作系统", "User-Agent"}
	sheetRows := make([][]string, 0, len(rows)+1)
	sheetRows = append(sheetRows, headers)
	for i := range rows {
		r := &rows[i]
		result := "失败"
		if r.Success == "Y" {
			result = "成功"
		}
		sheetRows = append(sheetRows, []string{
			r.CreatedAt.Format("2006-01-02 15:04:05"),
			r.Username,
			r.Module,
			r.Action,
			result,
			strconv.Itoa(r.RespCode),
			strconv.FormatInt(r.CostMs, 10),
			r.IP,
			r.IPRegion,
			r.Method,
			r.Path,
			r.Browser,
			r.OS,
			r.UserAgent,
		})
	}
	data, err := xlsx.Build("audit", sheetRows)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	filename := "操作日志.xlsx"
	if loginOnly {
		filename = "登录日志.xlsx"
	}
	return data, filename, nil
}

func itemFromModel(r *models.AdminAuditLog) Item {
	return Item{
		ID:        strconv.FormatUint(r.ID, 10),
		Module:    r.Module,
		Action:    r.Action,
		Method:    r.Method,
		Path:      r.Path,
		UserId:    r.UserId,
		Username:  r.Username,
		Guard:     r.Guard,
		IP:        r.IP,
		IPRegion:  r.IPRegion,
		UserAgent: r.UserAgent,
		Browser:   r.Browser,
		OS:        r.OS,
		ReqBody:   r.ReqBody,
		RespBody:  r.RespBody,
		RespCode:  r.RespCode,
		Success:   r.Success,
		CostMs:    r.CostMs,
		CreatedAt: r.CreatedAt.Unix(),
	}
}

func trim(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
