// Package user 实现管理后台端的用户管理、会话踢下线与临时按钮权限业务逻辑。
package user

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// ExtraPermissions 返回用户角色菜单 ID 与当前有效临时授权列表。
func (s *Service) ExtraPermissions(ctx context.Context, identity *support.Identity, rawID string) (*ExtraPermissionView, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	userID, aerr := parseUserID(rawID)
	if aerr != nil {
		return nil, aerr
	}
	var target models.AdminUser
	if err := s.users.FirstByID(ctx, userID, &target); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	var roleMenuIDs []uint64
	if err := s.users.DB().WithContext(ctx).Table("admin_role_menu").
		Joins("JOIN admin_user_role ON admin_user_role.role_id = admin_role_menu.role_id").
		Joins("JOIN admin_role ON admin_role.id = admin_user_role.role_id").
		Where("admin_user_role.user_id = ? AND admin_role.status = ? AND admin_role.deleted_at IS NULL", userID, models.AdminStatusEnabled).
		Distinct("admin_role_menu.menu_id").
		Order("admin_role_menu.menu_id ASC").
		Pluck("admin_role_menu.menu_id", &roleMenuIDs).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var menus []models.AdminMenu
	if err := s.users.DB().WithContext(ctx).Find(&menus).Error; err != nil {
		return nil, shared.Internal(err)
	}
	menuMap := make(map[uint64]*models.AdminMenu, len(menus))
	for i := range menus {
		menuMap[menus[i].ID] = &menus[i]
	}
	now := time.Now().Unix()
	type extraRow struct {
		MenuId            uint64
		ExpiresAt         int64
		Reason            string
		CreatedBy         uint64
		Title             string
		Permission        string
		CreatedByUsername string
		CreatedByNickname string
	}
	var rows []extraRow
	if err := s.users.DB().WithContext(ctx).Table("admin_user_extra_permission AS ep").
		Joins("JOIN admin_menu AS m ON m.id = ep.menu_id").
		Joins("LEFT JOIN admin_user AS u ON u.id = ep.created_by").
		Where("ep.user_id = ? AND m.deleted_at IS NULL AND (ep.expires_at = 0 OR ep.expires_at > ?)", userID, now).
		Order("ep.expires_at ASC, ep.menu_id ASC").
		Select("ep.menu_id AS menu_id, ep.expires_at AS expires_at, ep.reason AS reason, ep.created_by AS created_by, m.title AS title, m.permission AS permission, COALESCE(u.username, '') AS created_by_username, COALESCE(u.nickname, '') AS created_by_nickname").
		Scan(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	view := &ExtraPermissionView{
		RoleMenuIDs: make([]string, 0, len(roleMenuIDs)),
		Extra:       make([]ExtraPermissionItem, 0, len(rows)),
	}
	for _, id := range roleMenuIDs {
		view.RoleMenuIDs = append(view.RoleMenuIDs, strconv.FormatUint(id, 10))
	}
	for _, row := range rows {
		creatorName := row.CreatedByNickname
		if creatorName == "" {
			creatorName = row.CreatedByUsername
		}
		if creatorName == "" {
			creatorName = strconv.FormatUint(row.CreatedBy, 10)
		}
		pageTitle := ""
		if m, ok := menuMap[row.MenuId]; ok {
			pageTitle = menuPageTitle(m, menuMap)
		}
		view.Extra = append(view.Extra, ExtraPermissionItem{
			MenuID:        strconv.FormatUint(row.MenuId, 10),
			Title:         row.Title,
			Permission:    row.Permission,
			PageTitle:     pageTitle,
			ExpiresAt:     row.ExpiresAt,
			Reason:        row.Reason,
			CreatedBy:     strconv.FormatUint(row.CreatedBy, 10),
			CreatedByName: creatorName,
		})
	}
	return view, nil
}

// GrantExtraPermissions 追加/续期临时按钮权限。
func (s *Service) GrantExtraPermissions(ctx context.Context, identity *support.Identity, in ExtraGrantInput) *axonhttp.Error {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return aerr
	}
	if in.UserID == 0 {
		return shared.BadRequest("缺少用户 ID")
	}
	var target models.AdminUser
	if err := s.users.FirstByID(ctx, in.UserID, &target); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardActorUserMutation(ctx, access, &target); aerr != nil {
		return aerr
	}
	menuIDs := dedupeUint64(in.MenuIDs)
	if len(menuIDs) == 0 {
		return shared.BadRequest("请选择要追加的按钮权限")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return shared.BadRequest("请填写授权原因")
	}
	if utf8.RuneCountInString(reason) > 255 {
		return shared.BadRequest("授权原因不能超过 255 个字符")
	}
	nowUnix := time.Now().Unix()
	if in.ExpiresAt < 0 {
		return shared.BadRequest("到期时间无效")
	}
	if in.ExpiresAt > 0 && in.ExpiresAt <= nowUnix {
		return shared.BadRequest("到期时间必须晚于当前时间")
	}
	var menus []models.AdminMenu
	if err := s.users.DB().WithContext(ctx).Model(&models.AdminMenu{}).Where("id IN ?", menuIDs).Find(&menus).Error; err != nil {
		return shared.Internal(err)
	}
	if len(menus) != len(menuIDs) {
		return shared.BadRequest("菜单权限不存在")
	}
	for i := range menus {
		if menus[i].Type != models.AdminMenuTypeButton || menus[i].Status != models.AdminStatusEnabled {
			return shared.BadRequest("只能授予启用的按钮权限")
		}
		if menus[i].Permission == "" {
			return shared.BadRequest("按钮权限标识为空")
		}
		if !hasAccessPermission(access, menus[i].Permission) {
			return shared.BadRequest("不能授予超出自身权限的临时权限")
		}
	}
	if !access.IsSuper && in.UserID == currentUserID(identity) {
		return shared.BadRequest("不能给当前账号授予临时权限")
	}
	creator := currentUserID(identity)
	now := time.Now()
	rows := make([]models.AdminUserExtraPermission, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		rows = append(rows, models.AdminUserExtraPermission{
			UserId:    in.UserID,
			MenuId:    menuID,
			ExpiresAt: in.ExpiresAt,
			Reason:    reason,
			CreatedBy: creator,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	if err := s.users.DB().WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "menu_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"expires_at", "reason", "created_by", "updated_at"}),
	}).Create(&rows).Error; err != nil {
		return shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return nil
}

// RevokeExtraPermissions 收回临时权限并强制目标用户重新登录。
func (s *Service) RevokeExtraPermissions(ctx context.Context, identity *support.Identity, userID uint64, menuIDs []uint64) *axonhttp.Error {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return aerr
	}
	if userID == 0 {
		return shared.BadRequest("缺少用户 ID")
	}
	var target models.AdminUser
	if err := s.users.FirstByID(ctx, userID, &target); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardActorUserMutation(ctx, access, &target); aerr != nil {
		return aerr
	}
	ids := dedupeUint64(menuIDs)
	if len(ids) == 0 {
		return shared.BadRequest("请选择要收回的权限")
	}
	if err := s.users.DB().WithContext(ctx).
		Where("user_id = ? AND menu_id IN ?", userID, ids).
		Delete(&models.AdminUserExtraPermission{}).Error; err != nil {
		return shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	s.revokeSessions(ctx, strconv.FormatUint(userID, 10))
	return nil
}
