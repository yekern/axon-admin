// Package rbac 负责管理后台端的权限解析：读取公用 models/repositories 中的
// 管理员、角色、菜单关系，输出角色/权限码供登录响应与 Axon RBAC 使用。
package rbac

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/cache"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

// ErrUserDisabled is returned when an admin account exists but is not enabled.
var ErrUserDisabled = errors.New("admin: user disabled")

// ErrUserExpired is returned when a temporary admin account passed expires_at.
var ErrUserExpired = errors.New("admin: user expired")

// Access is the resolved authorization view of one admin user.
type Access struct {
	User            *models.AdminUser
	RoleCodes       []string
	PermissionCodes []string
	IsSuper         bool
}

// API returns the roles and permission codes exposed to the frontend. Super
// admins receive "*:*:*"; other users get granted menu/button permissions plus
// personal profile permissions.
func (a *Access) API() (roles []string, permissions []string) {
	roles = append([]string{}, a.RoleCodes...)
	if a.IsSuper {
		return roles, []string{models.AdminSuperPermission}
	}
	seen := make(map[string]bool, len(a.PermissionCodes)+3)
	permissions = make([]string, 0, len(a.PermissionCodes)+3)
	for _, p := range append([]string{"profile:update", "profile:2fa", "profile:password"}, a.PermissionCodes...) {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		permissions = append(permissions, p)
	}
	return roles, permissions
}

// LoadAccess loads the user and their role/menu permissions. Disabled users
// return ErrUserDisabled; a missing user returns gorm.ErrRecordNotFound.
func LoadAccess(ctx context.Context, db *gorm.DB, userID uint64) (*Access, error) {
	if db == nil {
		return nil, errors.New("admin: database unavailable")
	}
	var user models.AdminUser
	if err := db.WithContext(ctx).Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	if user.Status != models.AdminStatusEnabled {
		return nil, ErrUserDisabled
	}
	if user.ExpiresAt > 0 && user.ExpiresAt <= time.Now().Unix() {
		return nil, ErrUserExpired
	}

	access := &Access{
		User:            &user,
		RoleCodes:       []string{},
		PermissionCodes: []string{},
	}

	var roleCodes []string
	if err := db.WithContext(ctx).Table("admin_role").
		Joins("JOIN admin_user_role ON admin_user_role.role_id = admin_role.id").
		Where("admin_user_role.user_id = ? AND admin_role.status = ? AND admin_role.deleted_at IS NULL", userID, models.AdminStatusEnabled).
		Order("admin_role.id ASC").
		Pluck("admin_role.code", &roleCodes).Error; err != nil {
		return nil, err
	}
	if roleCodes != nil {
		access.RoleCodes = roleCodes
	}
	for _, code := range access.RoleCodes {
		if code == models.AdminSuperRoleCode {
			access.IsSuper = true
			break
		}
	}
	if access.IsSuper {
		return access, nil
	}

	var perms []string
	if err := db.WithContext(ctx).Table("admin_menu").
		Joins("JOIN admin_role_menu ON admin_role_menu.menu_id = admin_menu.id").
		Joins("JOIN admin_role ON admin_role.id = admin_role_menu.role_id").
		Joins("JOIN admin_user_role ON admin_user_role.role_id = admin_role_menu.role_id").
		Where("admin_user_role.user_id = ? AND admin_menu.status = ? AND admin_menu.deleted_at IS NULL AND admin_menu.permission <> ''", userID, models.AdminStatusEnabled).
		Where("admin_role.status = ? AND admin_role.deleted_at IS NULL", models.AdminStatusEnabled).
		Distinct("admin_menu.permission").
		Pluck("admin_menu.permission", &perms).Error; err != nil {
		return nil, err
	}
	if perms != nil {
		access.PermissionCodes = perms
	}
	var extraPerms []string
	if err := db.WithContext(ctx).Table("admin_menu").
		Joins("JOIN admin_user_extra_permission ON admin_user_extra_permission.menu_id = admin_menu.id").
		Where("admin_user_extra_permission.user_id = ? AND admin_menu.status = ? AND admin_menu.deleted_at IS NULL AND admin_menu.permission <> '' AND (admin_user_extra_permission.expires_at = 0 OR admin_user_extra_permission.expires_at > ?)", userID, models.AdminStatusEnabled, time.Now().Unix()).
		Distinct("admin_menu.permission").
		Pluck("admin_menu.permission", &extraPerms).Error; err != nil {
		return nil, err
	}
	if extraPerms != nil {
		access.PermissionCodes = append(access.PermissionCodes, extraPerms...)
	}
	return access, nil
}

// AccessFor resolves the active account behind identity; disabled/expired/
// missing accounts and cleared sessions map to a session-expired error.
func AccessFor(ctx context.Context, db *gorm.DB, c cache.CacheInterface, identity *support.Identity) (*Access, *axonhttp.Error) {
	if identity == nil {
		return nil, shared.ErrUnauthorized
	}
	if c != nil {
		if !IsOnline(ctx, c, identity.UserID) {
			return nil, shared.ErrUnauthorized
		}
		if nonce, ok := SingleSessionNonce(ctx, c, identity.UserID); ok && !IdentityHasSessionRole(identity, nonce) {
			return nil, shared.ErrUnauthorized
		}
	}
	uid, err := strconv.ParseUint(identity.UserID, 10, 64)
	if err != nil {
		return nil, shared.ErrUnauthorized
	}
	access, err := LoadAccess(ctx, db, uid)
	if err != nil {
		if errors.Is(err, ErrUserDisabled) || errors.Is(err, ErrUserExpired) || errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.ErrUnauthorized
		}
		return nil, shared.Internal(err)
	}
	return access, nil
}
