// Package auth 实现管理后台端共享的登录、会话与个人中心业务逻辑。
package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/crypt"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

// Captcha 生成一次性图形验证码（Axon captcha）；安全设置关闭时返回 enabled=false。
func (s *Service) Captcha(ctx context.Context) (string, string, bool, *axonhttp.Error) {
	settings, serr := s.sys.Security(ctx)
	if serr != nil {
		return "", "", true, shared.Internal(serr)
	}
	if !settings.CaptchaEnabled {
		return "", "", false, nil
	}
	if s == nil || s.app == nil || s.app.Captcha() == nil {
		return "", "", true, shared.Internal(errors.New("admin auth: captcha service unavailable"))
	}
	id, payload, err := s.app.Captcha().Generate(ctx)
	if err != nil {
		return "", "", true, shared.Internal(err)
	}
	return id, payload.Image, true, nil
}

// Login 校验账号密码、渐进式验证码与失败锁定；若账号开启两步验证或安全策略
// 强制绑定 2FA，则返回一次性挑战令牌，不直接签发会话。
func (s *Service) Login(ctx context.Context, username, password, captchaID, captchaCode, ip string, rememberDevice bool, userAgent, currentDeviceToken string) (*LoginResult, string, *axonhttp.Error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, "", shared.BadRequest("请输入用户名")
	}

	security, serr := s.sys.Security(ctx)
	if serr != nil {
		return nil, "", shared.Internal(serr)
	}
	if _, locked := s.cacheGet(ctx, loginLockKey(username)); locked {
		return nil, "", shared.ErrLocked
	}
	failCount := 0
	if v, ok := s.cacheGet(ctx, loginFailKey(username)); ok {
		failCount = cacheInt(v)
	}
	if security.CaptchaEnabled && failCount >= captchaThreshold {
		if strings.TrimSpace(captchaID) == "" || strings.TrimSpace(captchaCode) == "" {
			return nil, "", shared.ErrCaptchaRequired
		}
		if s.app.Captcha() == nil || !s.app.Captcha().Verify(ctx, captchaID, captchaCode) {
			return nil, "", shared.ErrCaptchaInvalid
		}
	}

	var user models.AdminUser
	err := s.users.First(ctx, &user, "username = ?", username)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, "", shared.Internal(err)
	}
	if err != nil || !crypt.VerifyPassword(password, user.PasswordHash) {
		if n := s.recordLoginFailure(ctx, username); n >= maxLoginFailures {
			return nil, "", shared.ErrLocked
		}
		return nil, "", shared.ErrBadCredentials
	}
	if user.Status != models.AdminStatusEnabled {
		return nil, "", shared.ErrAccountDisabled
	}
	if user.ExpiresAt > 0 && user.ExpiresAt <= time.Now().Unix() {
		return nil, "", shared.ErrAccountExpired
	}
	s.clearLoginFailures(ctx, username)

	kind, kerr := s.loginSecondFactorKind(ctx, user.ID, security)
	if kerr != nil {
		return nil, "", shared.Internal(kerr)
	}
	if kind != "" {
		token, terr := s.createChallenge(ctx, user.ID, kind)
		if terr != nil {
			return nil, "", shared.Internal(terr)
		}
		res := &LoginResult{ChallengeToken: token, ExpiresIn: int(challengeTTL.Seconds())}
		if kind == challengeVerify {
			res.Require2FA = true
		} else {
			res.Require2FABind = true
		}
		return res, "", nil
	}
	return s.finishLogin(ctx, user, security, rememberDevice, ip, userAgent, currentDeviceToken)
}

// finishLogin 签发会话、更新最近登录并 (可选) 记录受信设备。
func (s *Service) finishLogin(ctx context.Context, user models.AdminUser, security sysconfig.SecuritySettings, rememberDevice bool, ip, userAgent, currentDeviceToken string) (*LoginResult, string, *axonhttp.Error) {
	access, err := rbac.LoadAccess(ctx, s.users.DB(), user.ID)
	if err != nil {
		if errors.Is(err, rbac.ErrUserDisabled) {
			return nil, "", shared.ErrAccountDisabled
		}
		if errors.Is(err, rbac.ErrUserExpired) {
			return nil, "", shared.ErrAccountExpired
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", shared.ErrUnauthorized
		}
		return nil, "", shared.Internal(err)
	}
	mgr := s.manager()
	if mgr == nil {
		return nil, "", shared.Internal(errors.New("admin auth: jwt guard unavailable"))
	}

	var last *LastLogin
	if user.LastLoginAt > 0 {
		last = &LastLogin{At: user.LastLoginAt, IP: user.LastLoginIp}
	}
	identity := &support.Identity{
		UserID: strconv.FormatUint(user.ID, 10),
		Roles:  access.RoleCodes,
	}
	uidStr := strconv.FormatUint(user.ID, 10)
	if security.SingleSession {
		_ = mgr.RevokeAll(uidStr)
		nonce, nerr := newSessionNonce()
		if nerr != nil {
			return nil, "", shared.Internal(nerr)
		}
		rbac.SetSingleSession(ctx, s.app.Cache(), uidStr, nonce)
		identity.Roles = append(append([]string{}, identity.Roles...), rbac.SessionRolePrefix+nonce)
	} else {
		rbac.ClearSingleSession(ctx, s.app.Cache(), uidStr)
	}
	accessToken, refreshToken, err := mgr.Sign(identity)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	now := time.Now()
	if uerr := s.users.DB().WithContext(ctx).Model(&models.AdminUser{}).Where("id = ?", user.ID).
		Updates(map[string]any{"last_login_at": now.Unix(), "last_login_ip": ip}).Error; uerr != nil {
		logger.WithContext(ctx).Error("admin: update last login failed: " + uerr.Error())
	}
	rbac.TouchSession(ctx, s.app.Cache(), uidStr)

	deviceToken := ""
	if rememberDevice {
		if token, derr := s.rememberDevice(ctx, user.ID, currentDeviceToken, ip, userAgent); derr != nil {
			logger.WithContext(ctx).Warn("admin: remember trusted device failed: " + derr.Error())
		} else {
			deviceToken = token
		}
	}

	roles, perms := access.API()
	return &LoginResult{
		ID:           uidStr,
		Avatar:       s.resolveAvatarURL(ctx, user.Avatar),
		Username:     user.Username,
		Nickname:     user.Nickname,
		Roles:        roles,
		Permissions:  perms,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Expires:      tokenExpiry(mgr, accessToken),
		LastLogin:    last,
	}, deviceToken, nil
}

// Refresh 轮换 refresh token 并返回新的 access/refresh 对。
func (s *Service) Refresh(ctx context.Context, refreshToken string) (*RefreshResult, *axonhttp.Error) {
	refreshToken = strings.TrimSpace(refreshToken)
	if refreshToken == "" {
		return nil, shared.BadRequest("缺少 refreshToken")
	}
	mgr := s.manager()
	if mgr == nil {
		return nil, shared.Internal(errors.New("admin auth: jwt guard unavailable"))
	}
	accessToken, newRefresh, err := mgr.Refresh(refreshToken)
	if err != nil {
		return nil, shared.ErrUnauthorized
	}
	identity, err := mgr.Parse(accessToken)
	if err != nil {
		return nil, shared.Internal(err)
	}
	uid, err := strconv.ParseUint(identity.UserID, 10, 64)
	if err != nil {
		_ = mgr.RevokeAll(identity.UserID)
		return nil, shared.ErrUnauthorized
	}
	var user models.AdminUser
	if err := s.users.FirstByID(ctx, uid, &user); err != nil || user.Status != models.AdminStatusEnabled || (user.ExpiresAt > 0 && user.ExpiresAt <= time.Now().Unix()) {
		_ = mgr.RevokeAll(identity.UserID)
		rbac.ClearSession(ctx, s.app.Cache(), identity.UserID)
		return nil, shared.ErrUnauthorized
	}
	if nonce, ok := rbac.SingleSessionNonce(ctx, s.app.Cache(), identity.UserID); ok {
		if !rbac.IdentityHasSessionRole(identity, nonce) {
			_ = mgr.RevokeAll(identity.UserID)
			rbac.ClearSession(ctx, s.app.Cache(), identity.UserID)
			return nil, shared.ErrUnauthorized
		}
		rbac.SetSingleSession(ctx, s.app.Cache(), identity.UserID, nonce)
	}
	rbac.TouchSession(ctx, s.app.Cache(), identity.UserID)
	expires := time.Now().Add(2 * time.Hour).Format(time.RFC3339)
	if !identity.ExpiresAt.IsZero() {
		expires = identity.ExpiresAt.Format(time.RFC3339)
	}
	return &RefreshResult{
		AccessToken:  accessToken,
		RefreshToken: newRefresh,
		Expires:      expires,
	}, nil
}

// Logout 吊销当前用户全部 refresh token 家族。
func (s *Service) Logout(ctx context.Context, identity *support.Identity) *axonhttp.Error {
	if identity == nil {
		return shared.ErrUnauthorized
	}
	mgr := s.manager()
	if mgr == nil {
		return shared.Internal(errors.New("admin auth: jwt guard unavailable"))
	}
	if err := mgr.RevokeAll(identity.UserID); err != nil {
		return shared.Internal(err)
	}
	rbac.ClearSession(ctx, s.app.Cache(), identity.UserID)
	return nil
}
