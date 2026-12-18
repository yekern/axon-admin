package admin

import (
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	sitesvc "axon-admin/internal/services/site"
	"axon-admin/internal/services/sysconfig"
)

// SiteHandler 处理站点品牌、安全设置与存储设置接口。
type SiteHandler struct {
	service *sitesvc.Service
}

// NewSiteHandler constructs SiteHandler.
func NewSiteHandler(service *sitesvc.Service) *SiteHandler {
	return &SiteHandler{service: service}
}

// BrandGet handles GET /admin/api/brand (public).
func (h *SiteHandler) BrandGet(c *router.Context) {
	res, err := h.service.Brand(c.Request.Context())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// BrandSave handles POST /admin/api/brand.
func (h *SiteHandler) BrandSave(c *router.Context) {
	var in adminreq.BrandSaveRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.SaveBrand(c.Request.Context(), c.Identity(), sitesvc.BrandInput{
		Name:          in.Name,
		LoginSubtitle: in.LoginSubtitle,
		Footer:        in.Footer,
		Logo:          in.Logo,
		PrimaryColor:  in.PrimaryColor,
		Radius:        in.Radius,
		ThemePack:     in.ThemePack,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// SecurityGet handles GET /admin/api/site/security.
func (h *SiteHandler) SecurityGet(c *router.Context) {
	res, err := h.service.Security(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// SecuritySave handles POST /admin/api/site/security.
func (h *SiteHandler) SecuritySave(c *router.Context) {
	var in adminreq.SecuritySaveRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.SaveSecurity(c.Request.Context(), c.Identity(), sysconfig.SecuritySettings{
		CaptchaEnabled:            in.CaptchaEnabled,
		TotpEnabled:               in.TotpEnabled,
		Require2FA:                in.Require2FA,
		RiskEnabled:               in.RiskEnabled,
		RiskCaptchaScore:          in.RiskCaptchaScore,
		RiskGeoEnabled:            in.RiskGeoEnabled,
		RiskIPWindowMinutes:       in.RiskIPWindowMinutes,
		SingleSession:             in.SingleSession,
		PasswordMinLength:         in.PasswordMinLength,
		PasswordRequireComplexity: in.PasswordRequireComplexity,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// StorageGet handles GET /admin/api/site/storage.
func (h *SiteHandler) StorageGet(c *router.Context) {
	res, err := h.service.Storage(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// StorageSave handles POST /admin/api/site/storage.
func (h *SiteHandler) StorageSave(c *router.Context) {
	var in adminreq.StorageSaveRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.SaveStorage(c.Request.Context(), c.Identity(), sitesvc.StorageSettings{
		AllowedTypes:      in.AllowedTypes,
		MaxUploadSize:     in.MaxUploadSize,
		ChunkSize:         in.ChunkSize,
		RatePerMinute:     in.RatePerMinute,
		DailyQuota:        in.DailyQuota,
		ImageEnabled:      in.ImageEnabled,
		ImageThumbMaxSide: in.ImageThumbMaxSide,
		ImageQualityLevel: in.ImageQualityLevel,
		ImageProcessor:    in.ImageProcessor,
		ImageServiceURL:   in.ImageServiceURL,
		ImageServiceKey:   in.ImageServiceKey,
		ImageServiceSalt:  in.ImageServiceSalt,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}
