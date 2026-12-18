// Package admin 是管理后台端的 HTTP handler（按域拆文件，共用 admin 包）。
package admin

import (
	"net/http"
	"strings"
	"time"

	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	authsvc "axon-admin/internal/services/auth"
)

// AuthHandler 处理管理后台登录、会话与个人中心接口。
type AuthHandler struct {
	service *authsvc.Service
}

// NewAuthHandler constructs AuthHandler.
func NewAuthHandler(service *authsvc.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

// Captcha handles GET /admin/api/auth/captcha.
func (h *AuthHandler) Captcha(c *router.Context) {
	id, image, enabled, err := h.service.Captcha(c.Request.Context())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(authsvc.CaptchaResult{CaptchaID: id, CaptchaImage: image, CaptchaEnabled: enabled})
}

// Login handles POST /admin/api/auth/login.
func (h *AuthHandler) Login(c *router.Context) {
	var in adminreq.LoginRequest
	if !in.Bind(c) {
		return
	}
	res, deviceToken, err := h.service.Login(c.Request.Context(), in.Username, in.Password, in.CaptchaID, in.CaptchaCode, c.ClientIP(), in.RememberDevice, c.GetHeader("User-Agent"), currentTrustedDeviceToken(c))
	if err != nil {
		c.Fail(err)
		return
	}
	if deviceToken != "" {
		setTrustedDeviceCookie(c, deviceToken)
	}
	c.Success(res)
}

// Login2FA handles POST /admin/api/auth/2fa/login.
func (h *AuthHandler) Login2FA(c *router.Context) {
	var in adminreq.Login2FARequest
	if !in.Bind(c) {
		return
	}
	res, deviceToken, err := h.service.Login2FA(c.Request.Context(), in.ChallengeToken, in.Code, in.RememberDevice, c.ClientIP(), c.GetHeader("User-Agent"), currentTrustedDeviceToken(c))
	if err != nil {
		c.Fail(err)
		return
	}
	if deviceToken != "" {
		setTrustedDeviceCookie(c, deviceToken)
	}
	c.Success(res)
}

// BindSetup handles POST /admin/api/auth/2fa/bind/setup.
func (h *AuthHandler) BindSetup(c *router.Context) {
	var in adminreq.TwoFABindSetupRequest
	if !in.Bind(c) {
		return
	}
	secret, otpauth, err := h.service.BindSetup(c.Request.Context(), in.ChallengeToken)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(authsvc.TwoFASetupResult{Secret: secret, OtpauthURL: otpauth})
}

// BindActivate handles POST /admin/api/auth/2fa/bind/activate.
func (h *AuthHandler) BindActivate(c *router.Context) {
	var in adminreq.TwoFABindActivateRequest
	if !in.Bind(c) {
		return
	}
	res, deviceToken, err := h.service.BindActivate(c.Request.Context(), in.ChallengeToken, in.Code, in.RememberDevice, c.ClientIP(), c.GetHeader("User-Agent"), currentTrustedDeviceToken(c))
	if err != nil {
		c.Fail(err)
		return
	}
	if deviceToken != "" {
		setTrustedDeviceCookie(c, deviceToken)
	}
	c.Success(res)
}

// Refresh handles POST /admin/api/auth/refresh.
func (h *AuthHandler) Refresh(c *router.Context) {
	var in adminreq.RefreshTokenRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Refresh(c.Request.Context(), in.RefreshToken)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Logout handles POST /admin/api/auth/logout.
func (h *AuthHandler) Logout(c *router.Context) {
	if err := h.service.Logout(c.Request.Context(), c.Identity()); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// UserInfo handles GET /admin/api/auth/userinfo.
func (h *AuthHandler) UserInfo(c *router.Context) {
	res, err := h.service.UserInfo(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ProfileGet handles GET /admin/api/auth/profile.
func (h *AuthHandler) ProfileGet(c *router.Context) {
	res, err := h.service.Profile(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ProfileUpdate handles POST /admin/api/auth/profile.
func (h *AuthHandler) ProfileUpdate(c *router.Context) {
	var in adminreq.ProfileUpdateRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.UpdateProfile(c.Request.Context(), c.Identity(), in.Avatar.String(), in.Nickname, in.Email, in.Mobile); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// ChangePassword handles POST /admin/api/auth/change-password.
func (h *AuthHandler) ChangePassword(c *router.Context) {
	var in adminreq.ChangePasswordRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.ChangePassword(c.Request.Context(), c.Identity(), in.Password, in.NewPassword, in.NewPasswordConfirm); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// VerifyPassword handles POST /admin/api/auth/verify-password.
func (h *AuthHandler) VerifyPassword(c *router.Context) {
	var in adminreq.VerifyPasswordRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.VerifyPassword(c.Request.Context(), c.Identity(), in.Password); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// TwoFAStatus handles GET /admin/api/auth/2fa/status.
func (h *AuthHandler) TwoFAStatus(c *router.Context) {
	res, err := h.service.TwoFAStatus(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Setup2FA handles POST /admin/api/auth/2fa/setup.
func (h *AuthHandler) Setup2FA(c *router.Context) {
	var in adminreq.TwoFAPasswordRequest
	if !in.Bind(c) {
		return
	}
	secret, otpauth, err := h.service.Setup2FA(c.Request.Context(), c.Identity(), in.Password)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(authsvc.TwoFASetupResult{Secret: secret, OtpauthURL: otpauth})
}

// Activate2FA handles POST /admin/api/auth/2fa/activate.
func (h *AuthHandler) Activate2FA(c *router.Context) {
	var in adminreq.TwoFACodeRequest
	if !in.Bind(c) {
		return
	}
	codes, err := h.service.Activate2FA(c.Request.Context(), c.Identity(), in.Password, in.Code)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(authsvc.RecoveryCodesResult{RecoveryCodes: codes})
}

// Disable2FA handles POST /admin/api/auth/2fa/disable.
func (h *AuthHandler) Disable2FA(c *router.Context) {
	var in adminreq.TwoFACodeRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Disable2FA(c.Request.Context(), c.Identity(), in.Password, in.Code); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// RegenerateRecoveryCodes handles POST /admin/api/auth/2fa/recovery-codes.
func (h *AuthHandler) RegenerateRecoveryCodes(c *router.Context) {
	var in adminreq.TwoFACodeRequest
	if !in.Bind(c) {
		return
	}
	codes, err := h.service.RegenerateRecoveryCodes(c.Request.Context(), c.Identity(), in.Password, in.Code)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(authsvc.RecoveryCodesResult{RecoveryCodes: codes})
}

// TrustedDevices handles GET /admin/api/auth/trusted-devices.
func (h *AuthHandler) TrustedDevices(c *router.Context) {
	res, err := h.service.TrustedDevices(c.Request.Context(), c.Identity(), currentTrustedDeviceToken(c))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RevokeTrustedDevice handles POST /admin/api/auth/trusted-devices/revoke.
func (h *AuthHandler) RevokeTrustedDevice(c *router.Context) {
	var in adminreq.TrustedDeviceRevokeRequest
	if !in.Bind(c) {
		return
	}
	clearCookie, err := h.service.RevokeTrustedDevice(c.Request.Context(), c.Identity(), in.ID, in.All, currentTrustedDeviceToken(c))
	if err != nil {
		c.Fail(err)
		return
	}
	if clearCookie {
		clearTrustedDeviceCookie(c)
	}
	c.Success(nil)
}

const trustedDeviceCookieName = "axon_admin_device"

func currentTrustedDeviceToken(c *router.Context) string {
	v, err := c.Cookie(trustedDeviceCookieName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

func setTrustedDeviceCookie(c *router.Context, token string) {
	if token == "" {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     trustedDeviceCookieName,
		Value:    token,
		Path:     "/admin/api",
		MaxAge:   int((30 * 24 * time.Hour).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https"),
	})
}

func clearTrustedDeviceCookie(c *router.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     trustedDeviceCookieName,
		Value:    "",
		Path:     "/admin/api",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   c.Request.TLS != nil || strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https"),
	})
}
