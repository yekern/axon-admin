package admin

import (
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	ccsvc "axon-admin/internal/services/clientconfig"
)

// ClientConfigHandler 处理客户端配置下发管理接口。
type ClientConfigHandler struct {
	service *ccsvc.Service
}

// NewClientConfigHandler constructs ClientConfigHandler.
func NewClientConfigHandler(service *ccsvc.Service) *ClientConfigHandler {
	return &ClientConfigHandler{service: service}
}

// List handles GET /admin/api/clientconfig/list.
func (h *ClientConfigHandler) List(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Candidates handles GET /admin/api/clientconfig/candidates.
func (h *ClientConfigHandler) Candidates(c *router.Context) {
	res, err := h.service.Candidates(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Publish handles POST /admin/api/clientconfig/publish.
func (h *ClientConfigHandler) Publish(c *router.Context) {
	var in adminreq.ClientConfigKeyRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Publish(c.Request.Context(), c.Identity(), in.ConfigKey); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Save handles POST /admin/api/clientconfig/save.
func (h *ClientConfigHandler) Save(c *router.Context) {
	var in adminreq.ClientConfigSaveRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Save(c.Request.Context(), c.Identity(), ccsvc.SaveInput{
		ConfigKey:     in.ConfigKey,
		ConfigValue:   in.ConfigValue,
		ValueType:     in.ValueType,
		ClientVisible: in.ClientVisible,
		Name:          in.Name,
		Remark:        in.Remark,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Remove handles POST /admin/api/clientconfig/delete.
func (h *ClientConfigHandler) Remove(c *router.Context) {
	var in adminreq.ClientConfigKeyRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Remove(c.Request.Context(), c.Identity(), in.ConfigKey); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}
