// Package admin 存放管理后台端的请求 DTO（按域分文件，共用 admin 包）。
package admin

import (
	"encoding/json"
	"strings"

	"github.com/yekern/axon/router"
)

// LoginRequest 是管理后台密码登录请求 DTO；验证码字段仅在挑战态必填，由服务层校验。
type LoginRequest struct {
	Username       string `json:"username" form:"username" validate:"required,max=64"`
	Password       string `json:"password" form:"password" validate:"required,max=128"`
	CaptchaID      string `json:"captcha_id" form:"captcha_id"`
	CaptchaCode    string `json:"captcha_code" form:"captcha_code"`
	RememberDevice bool   `json:"remember_device" form:"remember_device"`
}

// Bind binds the current request into r and validates it.
func (r *LoginRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// RefreshTokenRequest 是刷新登录态请求 DTO（字段名与前端 auth/refresh 对齐）。
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" form:"refreshToken" validate:"required"`
}

// Bind binds the current request into r and validates it.
func (r *RefreshTokenRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ProfileUpdateRequest 是个人资料更新请求 DTO。
type ProfileUpdateRequest struct {
	Avatar   FlexString `json:"avatar" form:"avatar"`
	Nickname string     `json:"nickname" form:"nickname" validate:"required,max=64"`
	Email    string     `json:"email" form:"email" validate:"omitempty,email,max=128"`
	Mobile   string     `json:"mobile" form:"mobile" validate:"omitempty,max=32"`
}

// Bind binds the current request into r and validates it.
func (r *ProfileUpdateRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// FlexString accepts JSON strings, numbers or null (e.g. avatar attachment IDs).
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*f = ""
		return nil
	}
	if s[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		*f = FlexString(str)
		return nil
	}
	*f = FlexString(s)
	return nil
}

// String returns the raw string value.
func (f FlexString) String() string { return string(f) }

// ChangePasswordRequest 是修改密码请求 DTO。
type ChangePasswordRequest struct {
	Password           string `json:"password" form:"password" validate:"required,max=128"`
	NewPassword        string `json:"new_password" form:"new_password" validate:"required,max=128"`
	NewPasswordConfirm string `json:"new_password_confirm" form:"new_password_confirm" validate:"required"`
}

// Bind binds the current request into r and validates it.
func (r *ChangePasswordRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// VerifyPasswordRequest 是锁屏解锁/二次校验密码请求 DTO。
type VerifyPasswordRequest struct {
	Password string `json:"password" form:"password" validate:"required,max=128"`
}

// Bind binds the current request into r and validates it.
func (r *VerifyPasswordRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// Login2FARequest 是登录第二步(2FA/TOTP 或恢复码)请求 DTO。
type Login2FARequest struct {
	ChallengeToken string `json:"challenge_token" validate:"required,max=128"`
	Code           string `json:"code" validate:"required,max=64"`
	RememberDevice bool   `json:"remember_device"`
}

// Bind binds and validates the request.
func (r *Login2FARequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// TwoFABindSetupRequest 是登录内强制绑定第一步请求。
type TwoFABindSetupRequest struct {
	ChallengeToken string `json:"challenge_token" validate:"required,max=128"`
}

// Bind binds and validates the request.
func (r *TwoFABindSetupRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// TwoFABindActivateRequest 是登录内强制绑定第二步请求。
type TwoFABindActivateRequest struct {
	ChallengeToken string `json:"challenge_token" validate:"required,max=128"`
	Code           string `json:"code" validate:"required,max=64"`
	RememberDevice bool   `json:"remember_device"`
}

// Bind binds and validates the request.
func (r *TwoFABindActivateRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// TwoFAPasswordRequest 是 2FA 绑定第一步(密码确认)请求。
type TwoFAPasswordRequest struct {
	Password string `json:"password" validate:"required,max=128"`
}

// Bind binds and validates the request.
func (r *TwoFAPasswordRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// TwoFACodeRequest 是 2FA 激活/关闭/重生成恢复码请求。
type TwoFACodeRequest struct {
	Password string `json:"password" validate:"required,max=128"`
	Code     string `json:"code" validate:"required,max=64"`
}

// Bind binds and validates the request.
func (r *TwoFACodeRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// TrustedDeviceRevokeRequest 是移除受信设备请求。
type TrustedDeviceRevokeRequest struct {
	ID  string `json:"id" validate:"max=64"`
	All bool   `json:"all"`
}

// Bind binds and validates the request.
func (r *TrustedDeviceRevokeRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
