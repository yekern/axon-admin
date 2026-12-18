package user

import (
	"context"
	"time"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

func hasAccessPermission(access *rbac.Access, code string) bool {
	if access == nil || code == "" {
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

// guardActorUserMutation 阻止非超管操作内置管理员或超级管理员账号。
func (s *Service) guardActorUserMutation(ctx context.Context, access *rbac.Access, target *models.AdminUser) *axonhttp.Error {
	if access == nil {
		return shared.ErrUnauthorized
	}
	if access.IsSuper || target == nil {
		return nil
	}
	if target.Username == models.AdminBuiltinUsername {
		return shared.BadRequest("无权操作超级管理员账号")
	}
	super, err := s.isSuperAdminUser(ctx, target.ID)
	if err != nil {
		return shared.Internal(err)
	}
	if super {
		return shared.BadRequest("无权操作超级管理员账号")
	}
	return nil
}

// guardSuperAdminUpdate 阻止改名/停用/去掉角色/删除最后一个超级管理员。
func (s *Service) guardSuperAdminUpdate(ctx context.Context, existing models.AdminUser, normalized SaveInput) *axonhttp.Error {
	if existing.Username == models.AdminBuiltinUsername {
		if normalized.Username != models.AdminBuiltinUsername {
			return shared.BadRequest("内置管理员用户名不可修改")
		}
		if normalized.Status != models.AdminStatusEnabled {
			return shared.BadRequest("内置管理员账号不可停用")
		}
		if normalized.ExpiresAt != 0 {
			return shared.BadRequest("内置管理员账号不可设置有效期")
		}
	}
	existingSuper, err := s.isSuperAdminUser(ctx, existing.ID)
	if err != nil {
		return shared.Internal(err)
	}
	if !existingSuper {
		return nil
	}
	newSuper, err := s.rolesContainSuper(ctx, normalized.RoleIDs)
	if err != nil {
		return shared.Internal(err)
	}
	if existing.Username == models.AdminBuiltinUsername && !newSuper {
		return shared.BadRequest("内置管理员必须保留超级管理员角色")
	}
	willStayActiveSuper := normalized.Status == models.AdminStatusEnabled && newSuper
	expiryChanged := normalized.ExpiresAt > 0 && normalized.ExpiresAt != existing.ExpiresAt
	if !willStayActiveSuper || expiryChanged {
		others, err := s.countOtherActiveSuperAdmins(ctx, existing.ID)
		if err != nil {
			return shared.Internal(err)
		}
		if others == 0 {
			switch {
			case normalized.Status != models.AdminStatusEnabled:
				return shared.BadRequest("至少保留一个启用的超级管理员账号")
			case !newSuper:
				return shared.BadRequest("至少保留一个超级管理员账号")
			case expiryChanged:
				return shared.BadRequest("最后一个超级管理员账号不可设置有效期")
			}
		}
	}
	return nil
}

func (s *Service) isSuperAdminUser(ctx context.Context, userID uint64) (bool, error) {
	var count int64
	err := s.users.DB().WithContext(ctx).Table("admin_user_role").
		Joins("JOIN admin_role ON admin_role.id = admin_user_role.role_id").
		Where("admin_user_role.user_id = ? AND admin_role.code = ? AND admin_role.status = ? AND admin_role.deleted_at IS NULL",
			userID, models.AdminSuperRoleCode, models.AdminStatusEnabled).
		Count(&count).Error
	return count > 0, err
}

func (s *Service) rolesContainSuper(ctx context.Context, roleIDs []uint64) (bool, error) {
	if len(roleIDs) == 0 {
		return false, nil
	}
	var count int64
	err := s.users.DB().WithContext(ctx).Model(&models.AdminRole{}).
		Where("id IN ? AND code = ? AND status = ? AND deleted_at IS NULL", roleIDs, models.AdminSuperRoleCode, models.AdminStatusEnabled).
		Count(&count).Error
	return count > 0, err
}

func (s *Service) countOtherActiveSuperAdmins(ctx context.Context, excludeID uint64) (int64, error) {
	now := time.Now().Unix()
	var count int64
	err := s.users.DB().WithContext(ctx).Table("admin_user AS u").
		Joins("JOIN admin_user_role AS ur ON ur.user_id = u.id").
		Joins("JOIN admin_role AS r ON r.id = ur.role_id").
		Where("u.deleted_at IS NULL AND u.id <> ? AND u.status = ? AND (u.expires_at = 0 OR u.expires_at > ?)",
			excludeID, models.AdminStatusEnabled, now).
		Where("r.deleted_at IS NULL AND r.status = ? AND r.code = ?", models.AdminStatusEnabled, models.AdminSuperRoleCode).
		Distinct("u.id").Count(&count).Error
	return count, err
}
