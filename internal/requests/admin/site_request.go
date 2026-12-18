package admin

import "github.com/yekern/axon/router"

// BrandSaveRequest 是 POST /brand 请求 DTO（logo 为附件 ID）。
type BrandSaveRequest struct {
	Name          string `json:"name"`
	LoginSubtitle string `json:"login_subtitle"`
	Footer        string `json:"footer"`
	Logo          string `json:"logo"`
	PrimaryColor  string `json:"primary_color"`
	Radius        int    `json:"radius"`
	ThemePack     string `json:"theme_pack"`
}

// Bind binds the current request into r and validates it.
func (r *BrandSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// SecuritySaveRequest 是 POST /site/security 请求 DTO。
type SecuritySaveRequest struct {
	CaptchaEnabled            bool `json:"captcha_enabled"`
	TotpEnabled               bool `json:"totp_enabled"`
	Require2FA                bool `json:"require_2fa"`
	RiskEnabled               bool `json:"risk_enabled"`
	RiskCaptchaScore          int  `json:"risk_captcha_score"`
	RiskGeoEnabled            bool `json:"risk_geo_enabled"`
	RiskIPWindowMinutes       int  `json:"risk_ip_window_minutes"`
	SingleSession             bool `json:"single_session"`
	PasswordMinLength         int  `json:"password_min_length"`
	PasswordRequireComplexity bool `json:"password_require_complexity"`
}

// Bind binds the current request into r and validates it.
func (r *SecuritySaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// StorageSaveRequest 是 POST /site/storage 请求 DTO。
type StorageSaveRequest struct {
	AllowedTypes      []string `json:"allowed_types"`
	MaxUploadSize     int64    `json:"max_upload_size"`
	ChunkSize         int64    `json:"chunk_size"`
	RatePerMinute     int64    `json:"rate_per_minute"`
	DailyQuota        int64    `json:"daily_quota"`
	ImageEnabled      bool     `json:"image_enabled"`
	ImageThumbMaxSide int      `json:"image_thumb_max_side"`
	ImageQualityLevel string   `json:"image_quality_level"`
	ImageProcessor    string   `json:"image_processor"`
	ImageServiceURL   string   `json:"image_service_url"`
	ImageServiceKey   string   `json:"image_service_key"`
	ImageServiceSalt  string   `json:"image_service_salt"`
}

// Bind binds the current request into r and validates it.
func (r *StorageSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ClientConfigSaveRequest 是 clientconfig/save 请求 DTO。
type ClientConfigSaveRequest struct {
	ConfigKey     string `json:"config_key" validate:"required,max=128"`
	ConfigValue   string `json:"config_value"`
	ValueType     string `json:"value_type" validate:"required,max=16"`
	ClientVisible string `json:"client_visible" validate:"omitempty,oneof=Y N"`
	Name          string `json:"name" validate:"required,max=128"`
	Remark        string `json:"remark" validate:"max=256"`
}

// Bind binds the current request into r and validates it.
func (r *ClientConfigSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ClientConfigKeyRequest 是 publish/delete 请求体。
type ClientConfigKeyRequest struct {
	ConfigKey string `json:"config_key" validate:"required,max=128"`
}

// Bind binds the current request into r and validates it.
func (r *ClientConfigKeyRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
