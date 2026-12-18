// Package notify 实现站内广播通知、已读状态与外发告警(Webhook/邮件)。
package notify

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/response"
)

// Service 负责通知与告警业务。
type Service struct {
	app      *axon.Application
	cfg      *sysconfig.Service
	notifies *repositories.SysNotifyRepository
	reads    *repositories.SysNotifyReadRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:      app,
		cfg:      sysconfig.NewService(app),
		notifies: repositories.NewSysNotifyRepository(app),
		reads:    repositories.NewSysNotifyReadRepository(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.notifies.DB(), s.app.Cache(), identity)
}

func userID(identity *support.Identity) uint64 {
	if identity == nil {
		return 0
	}
	id, _ := strconv.ParseUint(identity.UserID, 10, 64)
	return id
}

// List 返回当前用户通知分页(含已读态与未读总数)。
func (s *Service) List(ctx context.Context, identity *support.Identity, q database.Query) (*InboxResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q)
	uid := userID(identity)
	db := s.notifies.DB().WithContext(ctx).Model(&models.SysNotify{})
	var total, unread int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	if err := s.notifies.DB().WithContext(ctx).Model(&models.SysNotify{}).
		Where("NOT EXISTS (SELECT 1 FROM sys_notify_read r WHERE r.notify_id = sys_notify.id AND r.user_id = ?)", uid).
		Count(&unread).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SysNotify
	if err := db.Order("created_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	readMap := map[uint64]bool{}
	if len(rows) > 0 {
		ids := make([]uint64, len(rows))
		for i := range rows {
			ids[i] = rows[i].ID
		}
		var readIDs []uint64
		if err := s.reads.DB().WithContext(ctx).Model(&models.SysNotifyRead{}).
			Where("user_id = ? AND notify_id IN ?", uid, ids).
			Pluck("notify_id", &readIDs).Error; err != nil {
			return nil, shared.Internal(err)
		}
		for _, id := range readIDs {
			readMap[id] = true
		}
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		it := itemFromModel(&rows[i])
		it.IsRead = readMap[rows[i].ID]
		items = append(items, it)
	}
	return &InboxResult{Items: items, Total: total, Unread: unread}, nil
}

// Unread 返回当前用户未读数。
func (s *Service) Unread(ctx context.Context, identity *support.Identity) (*CountResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var unread int64
	if err := s.notifies.DB().WithContext(ctx).Model(&models.SysNotify{}).
		Where("NOT EXISTS (SELECT 1 FROM sys_notify_read r WHERE r.notify_id = sys_notify.id AND r.user_id = ?)", userID(identity)).
		Count(&unread).Error; err != nil {
		return nil, shared.Internal(err)
	}
	return &CountResult{Count: unread}, nil
}

// Page 返回管理端通知历史分页(不含已读态)。
func (s *Service) Page(ctx context.Context, identity *support.Identity, q database.Query) (*database.ListResult[Item], *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q)
	db := s.notifies.DB().WithContext(ctx).Model(&models.SysNotify{})
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.SysNotify
	if err := db.Order("created_at DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		items = append(items, itemFromModel(&rows[i]))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// NotifyRead 标记单条或全部通知为已读。
func (s *Service) NotifyRead(ctx context.Context, identity *support.Identity, rawID string, all bool) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	uid := userID(identity)
	now := time.Now()
	if all {
		var ids []uint64
		if err := s.notifies.DB().WithContext(ctx).Model(&models.SysNotify{}).Pluck("id", &ids).Error; err != nil {
			return shared.Internal(err)
		}
		if len(ids) == 0 {
			return nil
		}
		var readIDs []uint64
		if err := s.reads.DB().WithContext(ctx).Model(&models.SysNotifyRead{}).
			Where("user_id = ? AND notify_id IN ?", uid, ids).Pluck("notify_id", &readIDs).Error; err != nil {
			return shared.Internal(err)
		}
		exists := map[uint64]bool{}
		for _, id := range readIDs {
			exists[id] = true
		}
		rows := make([]models.SysNotifyRead, 0, len(ids))
		for _, id := range ids {
			if !exists[id] {
				rows = append(rows, models.SysNotifyRead{UserId: uid, NotifyId: id, ReadAt: now})
			}
		}
		if len(rows) > 0 {
			if err := s.reads.DB().WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&rows, 200).Error; err != nil {
				return shared.Internal(err)
			}
		}
		return nil
	}
	id, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || id == 0 {
		return shared.BadRequest("缺少通知 ID")
	}
	var n models.SysNotify
	if err := s.notifies.FirstByID(ctx, id, &n); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	row := models.SysNotifyRead{UserId: uid, NotifyId: id, ReadAt: now}
	if err := s.reads.DB().WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Create 发布全员广播通知(支持 Idempotency-Key 幂等与告警外发)。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in CreateInput, idempotencyKey string) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	title := strings.TrimSpace(in.Title)
	content := strings.TrimSpace(in.Content)
	level := strings.ToLower(strings.TrimSpace(in.Level))
	module := strings.TrimSpace(in.Module)
	link := strings.TrimSpace(in.Link)
	if title == "" {
		return nil, shared.BadRequest("请输入通知标题")
	}
	if utf8.RuneCountInString(title) > 200 {
		return nil, shared.BadRequest("通知标题不能超过 200 个字符")
	}
	if utf8.RuneCountInString(content) > 2000 {
		return nil, shared.BadRequest("通知内容不能超过 2000 个字符")
	}
	if level == "" {
		level = "info"
	}
	if !validLevel(level) {
		return nil, shared.BadRequest("通知级别无效")
	}
	if module == "" {
		module = "admin"
	}
	if utf8.RuneCountInString(module) > 64 {
		return nil, shared.BadRequest("来源模块过长")
	}
	if link != "" {
		if !strings.HasPrefix(link, "/") || strings.HasPrefix(link, "//") || strings.Contains(link, "://") || strings.ContainsAny(link, " \t\r\n") {
			return nil, shared.BadRequest("跳转路径必须是站内绝对路径（以 / 开头）")
		}
		if utf8.RuneCountInString(link) > 255 {
			return nil, shared.BadRequest("跳转路径过长")
		}
	}
	idemKey := strings.TrimSpace(idempotencyKey)
	if idemKey != "" && s.app != nil && s.app.Cache() != nil {
		if len(idemKey) > 128 {
			idemKey = idemKey[:128]
		}
		ck := "notify:idem:" + idemKey
		if v, ok := s.app.Cache().Get(ctx, ck); ok {
			return &response.IDResult{ID: fmt.Sprint(v)}, nil
		}
	}
	uid := userID(identity)
	createdBy := ""
	if uid != 0 {
		var u models.AdminUser
		if err := s.app.DB().WithContext(ctx).Select("username").Where("id = ?", uid).First(&u).Error; err == nil {
			createdBy = u.Username
		}
	}
	row := models.SysNotify{Title: title, Content: content, Level: level, Module: module, Link: link, CreatedBy: createdBy, CreatedById: uid}
	if err := s.notifies.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	idStr := strconv.FormatUint(row.ID, 10)
	if idemKey != "" && s.app != nil && s.app.Cache() != nil {
		_ = s.app.Cache().Set(ctx, "notify:idem:"+idemKey, idStr, idempotencyCacheTTL)
	}
	s.maybeDispatchAlert(ctx, &row)
	return &response.IDResult{ID: idStr}, nil
}

func itemFromModel(row *models.SysNotify) Item {
	return Item{
		ID:        strconv.FormatUint(row.ID, 10),
		Title:     row.Title,
		Content:   row.Content,
		Level:     row.Level,
		Module:    row.Module,
		Link:      row.Link,
		CreatedAt: row.CreatedAt.Unix(),
		CreatedBy: row.CreatedBy,
	}
}

func validLevel(level string) bool {
	switch level {
	case "info", "success", "warning", "error":
		return true
	}
	return false
}
