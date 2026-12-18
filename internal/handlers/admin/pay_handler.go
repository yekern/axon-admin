package admin

import (
	"strconv"

	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	paysvc "axon-admin/internal/services/pay"
)

// PayHandler 处理支付渠道接口。
type PayHandler struct {
	service *paysvc.Service
}

// NewPayHandler 构造 PayHandler。
func NewPayHandler(service *paysvc.Service) *PayHandler {
	return &PayHandler{service: service}
}

// List handles GET /admin/api/pay/channel/list.
func (h *PayHandler) List(c *router.Context) {
	items, err := h.service.List(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(items)
}

// Create handles POST /admin/api/pay/channel/create.
func (h *PayHandler) Create(c *router.Context) {
	var req adminreq.PayChannelSaveRequest
	if !req.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), payInput(req))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Update handles POST /admin/api/pay/channel/update.
func (h *PayHandler) Update(c *router.Context) {
	var req adminreq.PayChannelSaveRequest
	if !req.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), payInput(req))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Delete handles POST /admin/api/pay/channel/delete?id=.
func (h *PayHandler) Delete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Test handles POST /admin/api/pay/channel/test.
func (h *PayHandler) Test(c *router.Context) {
	var req adminreq.PayChannelIDRequest
	if !req.Bind(c) {
		return
	}
	if err := h.service.Test(c.Request.Context(), c.Identity(), strconv.FormatUint(req.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func payInput(req adminreq.PayChannelSaveRequest) paysvc.SaveInput {
	return paysvc.SaveInput{
		ID:                 req.ID.Uint64(),
		Name:               req.Name,
		Driver:             req.Driver,
		Status:             req.Status,
		AppId:              req.AppId,
		MchId:              req.MchId,
		ApiV3Key:           req.ApiV3Key,
		MerchantSerialNo:   req.MerchantSerialNo,
		MerchantPrivateKey: req.MerchantPrivateKey,
		AppPrivateKey:      req.AppPrivateKey,
		AlipayPublicKey:    req.AlipayPublicKey,
		Gateway:            req.Gateway,
		NotifyUrl:          req.NotifyUrl,
		Remark:             req.Remark,
	}
}
