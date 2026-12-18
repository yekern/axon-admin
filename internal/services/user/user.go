// Package user 实现管理后台端的用户管理、会话踢下线与临时按钮权限业务逻辑。
package user

import (
	"context"
	"errors"
	"strconv"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/crypt"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/response"
)

// Create 新增用户。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return nil, aerr
	}
	normalized, aerr := normalizeInput(in, true)
	if aerr != nil {
		return nil, aerr
	}
	if normalized.ExpiresAt > 0 && normalized.ExpiresAt <= time.Now().Unix() {
		return nil, shared.BadRequest("到期时间必须晚于当前时间")
	}
	if aerr := s.sys.ValidatePassword(ctx, normalized.Password); aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureUsernameUnique(ctx, normalized.Username, 0); aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateRefs(ctx, normalized); aerr != nil {
		return nil, aerr
	}
	if !access.IsSuper {
		if isSuper, err := s.rolesContainSuper(ctx, normalized.RoleIDs); err != nil {
			return nil, shared.Internal(err)
		} else if isSuper {
			return nil, shared.BadRequest("仅超级管理员可授予超级管理员角色")
		}
	}
	hash, err := crypt.HashPassword(normalized.Password)
	if err != nil {
		return nil, shared.Internal(err)
	}
	user := models.AdminUser{
		Username:     normalized.Username,
		PasswordHash: hash,
		Nickname:     normalized.Nickname,
		Email:        normalized.Email,
		Mobile:       normalized.Mobile,
		Status:       normalized.Status,
		ExpiresAt:    normalized.ExpiresAt,
	}
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return replaceUserLinks(tx, user.ID, normalized)
	}); err != nil {
		return nil, shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return &response.IDResult{ID: strconv.FormatUint(user.ID, 10)}, nil
}

// Update 编辑用户。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少用户 ID")
	}
	var existing models.AdminUser
	if err := s.users.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	if aerr := s.guardDemoAccount(ctx, &existing); aerr != nil {
		return nil, aerr
	}
	if s.demoProtected() && in.Password != "" {
		return nil, shared.BadRequest("演示环境禁止修改密码")
	}
	normalized, aerr := normalizeInput(in, false)
	if aerr != nil {
		return nil, aerr
	}
	currentID := currentUserID(identity)
	if currentID == existing.ID && normalized.Status != models.AdminStatusEnabled {
		return nil, shared.BadRequest("不能停用当前登录账号")
	}
	if normalized.ExpiresAt > 0 && normalized.ExpiresAt <= time.Now().Unix() && normalized.ExpiresAt != existing.ExpiresAt {
		return nil, shared.BadRequest("到期时间必须晚于当前时间")
	}
	if normalized.Password != "" {
		if aerr := s.sys.ValidatePassword(ctx, normalized.Password); aerr != nil {
			return nil, aerr
		}
	}
	if aerr := s.ensureUsernameUnique(ctx, normalized.Username, existing.ID); aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateRefs(ctx, normalized); aerr != nil {
		return nil, aerr
	}
	if aerr := s.guardActorUserMutation(ctx, access, &existing); aerr != nil {
		return nil, aerr
	}
	if !access.IsSuper {
		if isSuper, err := s.rolesContainSuper(ctx, normalized.RoleIDs); err != nil {
			return nil, shared.Internal(err)
		} else if isSuper {
			return nil, shared.BadRequest("仅超级管理员可授予超级管理员角色")
		}
	}
	if aerr := s.guardSuperAdminUpdate(ctx, existing, normalized); aerr != nil {
		return nil, aerr
	}
	passwordChanged := normalized.Password != ""
	var hash string
	if passwordChanged {
		var err error
		hash, err = crypt.HashPassword(normalized.Password)
		if err != nil {
			return nil, shared.Internal(err)
		}
	}
	existing.Username = normalized.Username
	existing.Nickname = normalized.Nickname
	existing.Email = normalized.Email
	existing.Mobile = normalized.Mobile
	existing.Status = normalized.Status
	existing.ExpiresAt = normalized.ExpiresAt
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"username":   existing.Username,
			"nickname":   existing.Nickname,
			"email":      existing.Email,
			"mobile":     existing.Mobile,
			"status":     existing.Status,
			"expires_at": existing.ExpiresAt,
		}
		if passwordChanged {
			updates["password_hash"] = hash
		}
		if err := tx.Model(&models.AdminUser{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
			return err
		}
		if passwordChanged || normalized.Status != models.AdminStatusEnabled {
			if err := tx.Where("user_id = ?", existing.ID).Delete(&models.AdminTrustedDevice{}).Error; err != nil {
				return err
			}
		}
		return replaceUserLinks(tx, existing.ID, normalized)
	}); err != nil {
		return nil, shared.Internal(err)
	}
	if passwordChanged || normalized.Status != models.AdminStatusEnabled {
		s.revokeSessions(ctx, strconv.FormatUint(existing.ID, 10))
	}
	s.invalidatePermissions(ctx)
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除用户（内置管理员/当前登录账号拒绝，同时清理关联）。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return aerr
	}
	id, aerr := parseUserID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminUser
	if err := s.users.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardDemoAccount(ctx, &existing); aerr != nil {
		return aerr
	}
	if aerr := s.guardActorUserMutation(ctx, access, &existing); aerr != nil {
		return aerr
	}
	if existing.Username == models.AdminBuiltinUsername {
		return shared.BadRequest("不能删除内置管理员账号")
	}
	if currentUserID(identity) == existing.ID {
		return shared.BadRequest("不能删除当前登录账号")
	}
	if super, err := s.isSuperAdminUser(ctx, existing.ID); err != nil {
		return shared.Internal(err)
	} else if super {
		others, cerr := s.countOtherActiveSuperAdmins(ctx, existing.ID)
		if cerr != nil {
			return shared.Internal(cerr)
		}
		if others == 0 {
			return shared.BadRequest("至少保留一个超级管理员账号,无法删除")
		}
	}
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserRole{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserDept{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserPost{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserExtraPermission{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminTrustedDevice{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserTotp{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("user_id = ?", id).Delete(&models.AdminUserTotpRecovery{}).Error; err != nil {
			return err
		}
		return tx.Delete(&existing).Error
	}); err != nil {
		return shared.Internal(err)
	}
	s.revokeSessions(ctx, strconv.FormatUint(id, 10))
	s.invalidatePermissions(ctx)
	return nil
}

// Kick 强制下线：吊销目标用户全部会话并清除在线标记。
func (s *Service) Kick(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return aerr
	}
	id, aerr := parseUserID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminUser
	if err := s.users.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardDemoAccount(ctx, &existing); aerr != nil {
		return aerr
	}
	if aerr := s.guardActorUserMutation(ctx, access, &existing); aerr != nil {
		return aerr
	}
	s.revokeSessions(ctx, strconv.FormatUint(id, 10))
	s.invalidatePermissions(ctx)
	return nil
}

// Reset2FA 重置用户两步验证：删除 TOTP 绑定与恢复码，并强制下线。
func (s *Service) Reset2FA(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	access, aerr := s.access(ctx, identity)
	if aerr != nil {
		return aerr
	}
	id, aerr := parseUserID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminUser
	if err := s.users.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardDemoAccount(ctx, &existing); aerr != nil {
		return aerr
	}
	if aerr := s.guardActorUserMutation(ctx, access, &existing); aerr != nil {
		return aerr
	}
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&models.AdminUserTotp{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("user_id = ?", id).Delete(&models.AdminUserTotpRecovery{}).Error
	}); err != nil {
		return shared.Internal(err)
	}
	s.revokeSessions(ctx, strconv.FormatUint(id, 10))
	s.invalidatePermissions(ctx)
	return nil
}
