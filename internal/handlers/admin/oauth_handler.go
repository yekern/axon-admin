package admin

import (
	"strconv"

	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	oauthsvc "axon-admin/internal/services/oauth"
)

// OAuthHandler 处理三方登录渠道接口。
type OAuthHandler struct {
	service *oauthsvc.Service
}

// NewOAuthHandler 构造 OAuthHandler。
func NewOAuthHandler(service *oauthsvc.Service) *OAuthHandler {
	return &OAuthHandler{service: service}
}

// List handles GET /admin/api/oauth/channel/list.
func (h *OAuthHandler) List(c *router.Context) {
	items, err := h.service.List(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(items)
}

// Create handles POST /admin/api/oauth/channel/create.
func (h *OAuthHandler) Create(c *router.Context) {
	var req adminreq.OauthChannelSaveRequest
	if !req.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), oauthsvc.SaveInput{
		Name:       req.Name,
		Driver:     req.Driver,
		Status:     req.Status,
		AppId:      req.AppId,
		AppSecret:  req.AppSecret,
		PrivateKey: req.PrivateKey,
		ExtraJson:  req.ExtraJson,
		Remark:     req.Remark,
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Update handles POST /admin/api/oauth/channel/update.
func (h *OAuthHandler) Update(c *router.Context) {
	var req adminreq.OauthChannelSaveRequest
	if !req.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), oauthsvc.SaveInput{
		ID:         req.ID.Uint64(),
		Name:       req.Name,
		Driver:     req.Driver,
		Status:     req.Status,
		AppId:      req.AppId,
		AppSecret:  req.AppSecret,
		PrivateKey: req.PrivateKey,
		ExtraJson:  req.ExtraJson,
		Remark:     req.Remark,
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Delete handles POST /admin/api/oauth/channel/delete?id=.
func (h *OAuthHandler) Delete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Test handles POST /admin/api/oauth/channel/test.
func (h *OAuthHandler) Test(c *router.Context) {
	var req adminreq.OauthChannelIDRequest
	if !req.Bind(c) {
		return
	}
	if err := h.service.Test(c.Request.Context(), c.Identity(), strconv.FormatUint(req.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}
