// Package site 实现站点设置:品牌、登录安全策略与全局存储/图片策略。
package site

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	appconfig "axon-admin/config"
	"axon-admin/internal/repositories"
	attachmentsvc "axon-admin/internal/services/attachment"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

var (
	brandHexRe     = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
	brandAssetIDRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// BrandVO 是公开品牌信息（GET /admin/api/brand）。
type BrandVO struct {
	Name          string `json:"name"`
	LoginSubtitle string `json:"login_subtitle"`
	Footer        string `json:"footer"`
	LogoURL       string `json:"logo_url"`
	LogoID        string `json:"logo_id"`
	PrimaryColor  string `json:"primary_color"`
	Radius        int    `json:"radius"`
	ThemePack     string `json:"theme_pack"`
	DemoEnabled   bool   `json:"demo_enabled"`
	DemoUsername  string `json:"demo_username,omitempty"`
	DemoPassword  string `json:"demo_password,omitempty"`
}

// BrandInput 是保存站点品牌请求（logo 为附件 ID）。
type BrandInput struct {
	Name          string
	LoginSubtitle string
	Footer        string
	Logo          string
	PrimaryColor  string
	Radius        int
	ThemePack     string
}

// StorageSettings / DefaultStorageSettings are aliases of the sysconfig
// schema so upload services and site settings share one source of truth.
type StorageSettings = sysconfig.StorageSettings

// Service 负责站点设置读写。
type Service struct {
	app         *axon.Application
	cfg         *sysconfig.Service
	users       *repositories.AdminUserRepository
	attachments *attachmentsvc.Service
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:         app,
		cfg:         sysconfig.NewService(app),
		users:       repositories.NewAdminUserRepository(app),
		attachments: attachmentsvc.NewService(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) *axonhttp.Error {
	_, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	return aerr
}

var brandKeys = []struct {
	key  string
	name string
	typ  string
}{
	{"brand.name", "站点名称", "string"},
	{"brand.login_subtitle", "登录页副标题", "string"},
	{"brand.footer", "登录页页脚", "string"},
	{"brand.logo", "站点 Logo", "image"},
	{"brand.primary_color", "品牌主色", "string"},
	{"brand.radius", "品牌默认圆角", "int"},
	{"brand.theme_pack", "品牌默认主题包", "string"},
}

// Brand 返回已保存品牌配置（未配置字段为空/默认，由前端回退内置默认）。
func (s *Service) Brand(ctx context.Context) (BrandVO, *axonhttp.Error) {
	keys := make([]string, 0, len(brandKeys))
	for _, k := range brandKeys {
		keys = append(keys, k.key)
	}
	values, err := s.cfg.GetValues(ctx, keys)
	if err != nil {
		return BrandVO{}, shared.Internal(err)
	}
	out := BrandVO{
		Name:          values["brand.name"],
		LoginSubtitle: values["brand.login_subtitle"],
		Footer:        values["brand.footer"],
		LogoID:        values["brand.logo"],
		PrimaryColor:  values["brand.primary_color"],
		Radius:        8,
		ThemePack:     "graphite",
	}
	if v := strings.TrimSpace(values["brand.radius"]); v != "" {
		if n, perr := strconv.Atoi(v); perr == nil {
			out.Radius = n
		}
	}
	if v := strings.TrimSpace(values["brand.theme_pack"]); v != "" {
		out.ThemePack = v
	}
	if out.LogoID != "" {
		if u, ok := s.attachments.ResolveURL(ctx, out.LogoID, ""); ok {
			out.LogoURL = u
		}
	}
	demo := appconfig.LoadDemo(s.app)
	if demo.Enabled {
		out.DemoEnabled = true
		out.DemoUsername = strings.TrimSpace(demo.Username)
		out.DemoPassword = demo.Password
	}
	return out, nil
}

// normalizeBrandInput 清洗并校验品牌入参(不访问数据库)。
func normalizeBrandInput(in BrandInput) (BrandInput, *axonhttp.Error) {
	in.Name = strings.TrimSpace(in.Name)
	in.LoginSubtitle = strings.TrimSpace(in.LoginSubtitle)
	in.Footer = strings.TrimSpace(in.Footer)
	in.Logo = strings.TrimSpace(in.Logo)
	in.PrimaryColor = strings.ToLower(strings.TrimSpace(in.PrimaryColor))
	in.ThemePack = strings.TrimSpace(in.ThemePack)
	switch {
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("站点名称不能超过 64 个字符")
	case utf8.RuneCountInString(in.LoginSubtitle) > 256:
		return in, shared.BadRequest("登录页副标题不能超过 256 个字符")
	case utf8.RuneCountInString(in.Footer) > 256:
		return in, shared.BadRequest("登录页页脚不能超过 256 个字符")
	case utf8.RuneCountInString(in.Logo) > 64:
		return in, shared.BadRequest("站点 Logo ID 过长")
	case in.PrimaryColor != "" && !brandHexRe.MatchString(in.PrimaryColor):
		return in, shared.BadRequest("品牌主色格式无效，应为 #RGB 或 #RRGGBB")
	case in.Radius < 0 || in.Radius > 16:
		return in, shared.BadRequest("品牌默认圆角范围为 0-16")
	}
	if in.ThemePack != "" && in.ThemePack != "graphite" && in.ThemePack != "porcelain" && in.ThemePack != "midnight" {
		return in, shared.BadRequest("品牌默认主题包无效")
	}
	if in.Logo != "" && !brandAssetIDRe.MatchString(in.Logo) {
		return in, shared.BadRequest("站点 Logo 必须为素材库附件 ID")
	}
	return in, nil
}

// SaveBrand 保存站点品牌配置。
func (s *Service) SaveBrand(ctx context.Context, identity *support.Identity, in BrandInput) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	in, aerr := normalizeBrandInput(in)
	if aerr != nil {
		return aerr
	}
	if in.Logo != "" {
		if _, ok := s.attachments.ResolveURL(ctx, in.Logo, ""); !ok {
			return shared.BadRequest("站点 Logo 附件不存在")
		}
	}
	meta := make(map[string]sysconfig.Meta, len(brandKeys))
	for _, k := range brandKeys {
		meta[k.key] = sysconfig.Meta{ValueType: k.typ, Name: k.name}
	}
	entries := []sysconfig.Entry{
		{Key: "brand.name", Value: in.Name, Meta: meta["brand.name"]},
		{Key: "brand.login_subtitle", Value: in.LoginSubtitle, Meta: meta["brand.login_subtitle"]},
		{Key: "brand.footer", Value: in.Footer, Meta: meta["brand.footer"]},
		{Key: "brand.logo", Value: in.Logo, Meta: meta["brand.logo"]},
		{Key: "brand.primary_color", Value: in.PrimaryColor, Meta: meta["brand.primary_color"]},
		{Key: "brand.radius", Value: strconv.Itoa(in.Radius), Meta: meta["brand.radius"]},
		{Key: "brand.theme_pack", Value: in.ThemePack, Meta: meta["brand.theme_pack"]},
	}
	if err := s.cfg.UpsertValues(ctx, entries); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Security 返回登录安全设置（登录即可读）。
func (s *Service) Security(ctx context.Context, identity *support.Identity) (sysconfig.SecuritySettings, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return sysconfig.SecuritySettings{}, aerr
	}
	settings, err := s.cfg.Security(ctx)
	if err != nil {
		return sysconfig.SecuritySettings{}, shared.Internal(err)
	}
	return settings, nil
}

// SaveSecurity 保存登录安全设置。
func (s *Service) SaveSecurity(ctx context.Context, identity *support.Identity, in sysconfig.SecuritySettings) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	if appconfig.ProtectEnabled(s.app) {
		return shared.BadRequest("演示环境禁止修改安全设置")
	}
	return s.cfg.SaveSecurity(ctx, in)
}

// DefaultStorageSettings 返回存储策略默认值。
func DefaultStorageSettings() StorageSettings { return sysconfig.DefaultStorageSettings() }

// Storage 读取全局存储策略（登录即可读）。
func (s *Service) Storage(ctx context.Context, identity *support.Identity) (StorageSettings, *axonhttp.Error) {
	if aerr := s.access(ctx, identity); aerr != nil {
		return StorageSettings{}, aerr
	}
	out, err := s.cfg.Storage(ctx)
	if err != nil {
		return StorageSettings{}, shared.Internal(err)
	}
	if out.ImageServiceKey != "" {
		out.ImageServiceKey = "********"
	}
	if out.ImageServiceSalt != "" {
		out.ImageServiceSalt = "********"
	}
	return out, nil
}

// SaveStorage 校验并保存全局存储策略。
func (s *Service) SaveStorage(ctx context.Context, identity *support.Identity, in StorageSettings) *axonhttp.Error {
	if aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	return s.cfg.SaveStorage(ctx, in)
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

func boolYN(v bool) string {
	if v {
		return "Y"
	}
	return "N"
}
