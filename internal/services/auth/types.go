// Package auth 实现管理后台端共享的登录、会话与个人中心业务逻辑。
package auth

// LastLogin 是登录响应中的上次登录快照。
type LastLogin struct {
	At       int64  `json:"at"`
	IP       string `json:"ip"`
	Province string `json:"province"`
	City     string `json:"city"`
}

// LoginResult 是登录成功返回的会话与用户信息。
type LoginResult struct {
	ID             string     `json:"id"`
	Avatar         string     `json:"avatar"`
	Username       string     `json:"username"`
	Nickname       string     `json:"nickname"`
	Roles          []string   `json:"roles"`
	Permissions    []string   `json:"permissions"`
	AccessToken    string     `json:"accessToken"`
	RefreshToken   string     `json:"refreshToken"`
	Expires        string     `json:"expires"`
	LastLogin      *LastLogin `json:"last_login,omitempty"`
	Require2FA     bool       `json:"require_2fa,omitempty"`
	Require2FABind bool       `json:"require_2fa_bind,omitempty"`
	ChallengeToken string     `json:"challenge_token,omitempty"`
	ExpiresIn      int        `json:"expires_in,omitempty"`
	RecoveryCodes  []string   `json:"recovery_codes,omitempty"`
}

// RefreshResult 是刷新接口返回的新 token 对。
type RefreshResult struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Expires      string `json:"expires"`
}

// UserInfoResult 是 auth/userinfo 返回的当前用户信息。
type UserInfoResult struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	Nickname    string   `json:"nickname"`
	Avatar      string   `json:"avatar"`
	Email       string   `json:"email"`
	Mobile      string   `json:"mobile"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// ProfileResult 是个人中心资料。
type ProfileResult struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Nickname string   `json:"nickname"`
	Avatar   string   `json:"avatar"`
	Email    string   `json:"email"`
	Mobile   string   `json:"mobile"`
	Roles    []string `json:"roles"`
	LoginAt  string   `json:"login_at"`
	LoginIP  string   `json:"login_ip"`
}

// CaptchaResult 是图形验证码响应。
type CaptchaResult struct {
	CaptchaID      string `json:"captcha_id"`
	CaptchaImage   string `json:"captcha_image"`
	CaptchaEnabled bool   `json:"captcha_enabled"`
}

// TwoFAStatusResult 是两步验证状态响应。
type TwoFAStatusResult struct {
	Enabled           bool  `json:"enabled"`
	Pending           bool  `json:"pending"`
	BoundAt           int64 `json:"bound_at"`
	RecoveryCodesLeft int64 `json:"recovery_codes_left"`
}

// TwoFASetupResult 是 2FA 绑定密钥与 otpauth URL。
type TwoFASetupResult struct {
	Secret     string `json:"secret"`
	OtpauthURL string `json:"otpauth_url"`
}

// RecoveryCodesResult 是一次性恢复码列表。
type RecoveryCodesResult struct {
	RecoveryCodes []string `json:"recovery_codes"`
}
