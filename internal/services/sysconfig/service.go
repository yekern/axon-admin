// Package sysconfig 负责 sys_config 键值配置存储与登录安全策略读取/校验。
package sysconfig

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/shared"
)

// Meta 是新建 config 行时的默认元数据。
type Meta struct {
	ValueType string
	Name      string
	Remark    string
}

// Entry 是一次键值写入。
type Entry struct {
	Key   string
	Value string
	Meta  Meta
}

// Service 封装 sys_config 读写与共享策略。
type Service struct {
	app     *axon.Application
	configs *repositories.SysConfigRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, configs: repositories.NewSysConfigRepository(app)}
}

// DB exposes the repository DB for related transactional work.
func (s *Service) DB() *gorm.DB { return s.configs.DB() }

// ListAll 返回全部未删除配置行。
func (s *Service) ListAll(ctx context.Context) ([]models.SysConfig, error) {
	var rows []models.SysConfig
	if err := s.configs.DB().WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// FindByKey 按键查找配置行；不存在返回 (nil, nil)。
func (s *Service) FindByKey(ctx context.Context, key string) (*models.SysConfig, error) {
	var row models.SysConfig
	err := s.configs.First(ctx, &row, "config_key = ?", key)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

// CreateRow 新增配置行。
func (s *Service) CreateRow(ctx context.Context, row *models.SysConfig) error {
	return s.configs.Create(ctx, row)
}

// UpdateRow 全量保存配置行。
func (s *Service) UpdateRow(ctx context.Context, row *models.SysConfig) error {
	return s.configs.Update(ctx, row)
}

// GetValues 批量读取键值。
func (s *Service) GetValues(ctx context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	if len(keys) == 0 {
		return out, nil
	}
	var rows []models.SysConfig
	if err := s.configs.Find(ctx, &rows, "config_key IN ?", keys); err != nil {
		return nil, err
	}
	for i := range rows {
		out[rows[i].ConfigKey] = rows[i].ConfigValue
	}
	return out, nil
}

// UpsertValues 写入键值；已有行只更新 config_value（保留原有类型/名称/下发标记），不存在则按 meta 建行。
func (s *Service) UpsertValues(ctx context.Context, entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}
	return s.configs.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, e := range entries {
			var row models.SysConfig
			err := tx.Where("config_key = ?", e.Key).First(&row).Error
			if err == nil {
				updates := map[string]any{"config_value": e.Value}
				if row.Name == "" && e.Meta.Name != "" {
					updates["name"] = e.Meta.Name
				}
				if row.Remark == "" && e.Meta.Remark != "" {
					updates["remark"] = e.Meta.Remark
				}
				if row.ValueType == "" && e.Meta.ValueType != "" {
					updates["value_type"] = e.Meta.ValueType
				}
				if err := tx.Model(&models.SysConfig{}).Where("id = ?", row.ID).Updates(updates).Error; err != nil {
					return err
				}
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			valueType := e.Meta.ValueType
			if valueType == "" {
				valueType = "string"
			}
			row = models.SysConfig{
				ConfigKey:     e.Key,
				ConfigValue:   e.Value,
				ValueType:     valueType,
				ClientVisible: "N",
				Name:          e.Meta.Name,
				Remark:        e.Meta.Remark,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// SecuritySettings 是站点安全策略（保存在 sys_config 的 security.* 键）。
type SecuritySettings struct {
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

// DefaultSecuritySettings 与前端默认值一致。
func DefaultSecuritySettings() SecuritySettings {
	return SecuritySettings{
		CaptchaEnabled:            true,
		TotpEnabled:               true,
		Require2FA:                false,
		RiskEnabled:               true,
		RiskCaptchaScore:          45,
		RiskGeoEnabled:            true,
		RiskIPWindowMinutes:       60,
		SingleSession:             false,
		PasswordMinLength:         8,
		PasswordRequireComplexity: true,
	}
}

var securityKeys = []struct {
	key  string
	name string
}{
	{"security.captcha_enabled", "图形验证码"},
	{"security.totp_enabled", "两步验证(2FA)"},
	{"security.require_2fa", "强制绑定两步验证"},
	{"security.risk_enabled", "登录风控"},
	{"security.risk_captcha_score", "验证码分数阈值"},
	{"security.risk_geo_enabled", "异地登录计入风控"},
	{"security.risk_ip_window_minutes", "IP 失败计数窗口(分钟)"},
	{"security.single_session", "单点登录"},
	{"security.password_min_length", "密码最小长度"},
	{"security.password_require_complexity", "密码复杂度"},
}

func securityKeyList() []string {
	keys := make([]string, 0, len(securityKeys))
	for _, k := range securityKeys {
		keys = append(keys, k.key)
	}
	return keys
}

// Security 读取登录安全策略（未配置项回退默认值）。
func (s *Service) Security(ctx context.Context) (SecuritySettings, error) {
	values, err := s.GetValues(ctx, securityKeyList())
	if err != nil {
		return DefaultSecuritySettings(), err
	}
	out := DefaultSecuritySettings()
	if v, ok := values["security.captcha_enabled"]; ok {
		out.CaptchaEnabled = parseYN(v, out.CaptchaEnabled)
	}
	if v, ok := values["security.totp_enabled"]; ok {
		out.TotpEnabled = parseYN(v, out.TotpEnabled)
	}
	if v, ok := values["security.require_2fa"]; ok {
		out.Require2FA = parseYN(v, out.Require2FA)
	}
	if v, ok := values["security.risk_enabled"]; ok {
		out.RiskEnabled = parseYN(v, out.RiskEnabled)
	}
	if v, ok := values["security.risk_captcha_score"]; ok {
		out.RiskCaptchaScore = parseIntDefault(v, out.RiskCaptchaScore)
	}
	if v, ok := values["security.risk_geo_enabled"]; ok {
		out.RiskGeoEnabled = parseYN(v, out.RiskGeoEnabled)
	}
	if v, ok := values["security.risk_ip_window_minutes"]; ok {
		out.RiskIPWindowMinutes = parseIntDefault(v, out.RiskIPWindowMinutes)
	}
	if v, ok := values["security.single_session"]; ok {
		out.SingleSession = parseYN(v, out.SingleSession)
	}
	if v, ok := values["security.password_min_length"]; ok {
		out.PasswordMinLength = parseIntDefault(v, out.PasswordMinLength)
	}
	if v, ok := values["security.password_require_complexity"]; ok {
		out.PasswordRequireComplexity = parseYN(v, out.PasswordRequireComplexity)
	}
	return out, nil
}

// SaveSecurity 校验并保存登录安全策略。
func (s *Service) SaveSecurity(ctx context.Context, in SecuritySettings) *axonhttp.Error {
	switch {
	case in.RiskCaptchaScore < 1 || in.RiskCaptchaScore > 1000:
		return shared.BadRequest("验证码分数阈值范围为 1-1000")
	case in.RiskIPWindowMinutes < 1 || in.RiskIPWindowMinutes > 1440:
		return shared.BadRequest("IP 失败计数窗口范围为 1-1440 分钟")
	case in.PasswordMinLength < 6 || in.PasswordMinLength > 128:
		return shared.BadRequest("密码最小长度范围为 6-128")
	}
	nameMap := make(map[string]string, len(securityKeys))
	for _, k := range securityKeys {
		nameMap[k.key] = k.name
	}
	entries := []Entry{
		{Key: "security.captcha_enabled", Value: boolYN(in.CaptchaEnabled), Meta: Meta{ValueType: "bool", Name: nameMap["security.captcha_enabled"]}},
		{Key: "security.totp_enabled", Value: boolYN(in.TotpEnabled), Meta: Meta{ValueType: "bool", Name: nameMap["security.totp_enabled"]}},
		{Key: "security.require_2fa", Value: boolYN(in.Require2FA), Meta: Meta{ValueType: "bool", Name: nameMap["security.require_2fa"]}},
		{Key: "security.risk_enabled", Value: boolYN(in.RiskEnabled), Meta: Meta{ValueType: "bool", Name: nameMap["security.risk_enabled"]}},
		{Key: "security.risk_captcha_score", Value: strconv.Itoa(in.RiskCaptchaScore), Meta: Meta{ValueType: "int", Name: nameMap["security.risk_captcha_score"]}},
		{Key: "security.risk_geo_enabled", Value: boolYN(in.RiskGeoEnabled), Meta: Meta{ValueType: "bool", Name: nameMap["security.risk_geo_enabled"]}},
		{Key: "security.risk_ip_window_minutes", Value: strconv.Itoa(in.RiskIPWindowMinutes), Meta: Meta{ValueType: "int", Name: nameMap["security.risk_ip_window_minutes"]}},
		{Key: "security.single_session", Value: boolYN(in.SingleSession), Meta: Meta{ValueType: "bool", Name: nameMap["security.single_session"]}},
		{Key: "security.password_min_length", Value: strconv.Itoa(in.PasswordMinLength), Meta: Meta{ValueType: "int", Name: nameMap["security.password_min_length"]}},
		{Key: "security.password_require_complexity", Value: boolYN(in.PasswordRequireComplexity), Meta: Meta{ValueType: "bool", Name: nameMap["security.password_require_complexity"]}},
	}
	if err := s.UpsertValues(ctx, entries); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// ValidatePassword 按当前安全设置校验密码（长度与复杂度）；空密码由调用方判断。
func (s *Service) ValidatePassword(ctx context.Context, password string) *axonhttp.Error {
	settings, err := s.Security(ctx)
	if err != nil {
		return shared.Internal(err)
	}
	minLen := settings.PasswordMinLength
	if minLen < 6 {
		minLen = 8
	}
	n := utf8.RuneCountInString(password)
	if n < minLen {
		return shared.BadRequest(fmt.Sprintf("密码长度不能少于 %d 位", minLen))
	}
	if n > 128 {
		return shared.BadRequest("密码长度不能超过 128 位")
	}
	if !settings.PasswordRequireComplexity {
		return nil
	}
	var upper, lower, digit, special bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		default:
			special = true
		}
	}
	if !upper || !lower || !digit || !special {
		return shared.BadRequest("密码需同时包含大写字母、小写字母、数字和特殊字符")
	}
	return nil
}

// IsSensitiveKey 判断配置键是否为敏感凭据/调试键（禁止下发到客户端且不出现在候选中）。
func IsSensitiveKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, needle := range []string{"debug", "secret", "token", "password", "passwd", "private", "credential", "salt"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return strings.HasSuffix(k, "_key") || strings.HasSuffix(k, ".key") || strings.Contains(k, "access_key") || strings.Contains(k, "api_key")
}

func parseYN(v string, def bool) bool {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "Y", "1", "TRUE":
		return true
	case "N", "0", "FALSE":
		return false
	default:
		return def
	}
}

func parseIntDefault(v string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

func boolYN(v bool) string {
	if v {
		return "Y"
	}
	return "N"
}
