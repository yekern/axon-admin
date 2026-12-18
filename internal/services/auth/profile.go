// Package auth 实现管理后台端共享的登录、会话与个人中心业务逻辑。
package auth

import (
	"context"
	"strconv"
	"time"

	"github.com/yekern/axon/crypt"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// UserInfo 返回当前用户身份、角色与权限码。
func (s *Service) UserInfo(ctx context.Context, identity *support.Identity) (*UserInfoResult, *axonhttp.Error) {
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	roles, perms := access.API()
	u := access.User
	return &UserInfoResult{
		ID:          strconv.FormatUint(u.ID, 10),
		Username:    u.Username,
		Nickname:    u.Nickname,
		Avatar:      s.resolveAvatarURL(ctx, u.Avatar),
		Email:       u.Email,
		Mobile:      u.Mobile,
		Roles:       roles,
		Permissions: perms,
	}, nil
}

// Profile 返回当前用户个人资料。
func (s *Service) Profile(ctx context.Context, identity *support.Identity) (*ProfileResult, *axonhttp.Error) {
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	u := access.User
	loginAt := ""
	if u.LastLoginAt > 0 {
		loginAt = time.Unix(u.LastLoginAt, 0).Format("2006-01-02 15:04:05")
	}
	return &ProfileResult{
		ID:       strconv.FormatUint(u.ID, 10),
		Username: u.Username,
		Nickname: u.Nickname,
		Avatar:   avatarRefForForm(u.Avatar),
		Email:    u.Email,
		Mobile:   u.Mobile,
		Roles:    access.RoleCodes,
		LoginAt:  loginAt,
		LoginIP:  u.LastLoginIp,
	}, nil
}

// UpdateProfile 更新当前用户可编辑资料。
func (s *Service) UpdateProfile(ctx context.Context, identity *support.Identity, avatar, nickname, email, mobile string) *axonhttp.Error {
	if s.demoProtected() {
		return shared.BadRequest("演示环境禁止修改个人资料")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return aerr
	}
	avatar = normalizeAvatarRef(avatar)
	err := s.users.DB().WithContext(ctx).Model(&models.AdminUser{}).Where("id = ?", access.User.ID).
		Updates(map[string]any{
			"avatar":   avatar,
			"nickname": nickname,
			"email":    email,
			"mobile":   mobile,
		}).Error
	if err != nil {
		return shared.Internal(err)
	}
	return nil
}

// ChangePassword 校验旧密码、更新密码哈希并吊销全部 refresh token。
func (s *Service) ChangePassword(ctx context.Context, identity *support.Identity, password, newPassword, confirm string) *axonhttp.Error {
	if s.demoProtected() {
		return shared.BadRequest("演示环境禁止修改密码")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return aerr
	}
	if newPassword != confirm {
		return shared.BadRequest("两次输入的新密码不一致")
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return shared.BadRequest("当前密码错误")
	}
	if aerr := s.sys.ValidatePassword(ctx, newPassword); aerr != nil {
		return aerr
	}
	hash, err := crypt.HashPassword(newPassword)
	if err != nil {
		return shared.Internal(err)
	}
	if err := s.users.DB().WithContext(ctx).Model(&models.AdminUser{}).Where("id = ?", access.User.ID).
		Update("password_hash", hash).Error; err != nil {
		return shared.Internal(err)
	}
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).Delete(&models.AdminTrustedDevice{}).Error; err != nil {
		return shared.Internal(err)
	}
	if mgr := s.manager(); mgr != nil {
		_ = mgr.RevokeAll(strconv.FormatUint(access.User.ID, 10))
	}
	rbac.ClearSession(ctx, s.app.Cache(), strconv.FormatUint(access.User.ID, 10))
	return nil
}

// VerifyPassword 校验当前账号密码（锁屏解锁，不签发新会话）。
func (s *Service) VerifyPassword(ctx context.Context, identity *support.Identity, password string) *axonhttp.Error {
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return aerr
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return shared.BadRequest("密码错误")
	}
	return nil
}
