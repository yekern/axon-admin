package admin

import (
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	smssvc "axon-admin/internal/services/sms"
	"axon-admin/internal/shared"
)

// SmsHandler 处理短信渠道、模版、测试发送与日志接口。
type SmsHandler struct {
	service *smssvc.Service
}

// NewSmsHandler constructs SmsHandler.
func NewSmsHandler(service *smssvc.Service) *SmsHandler {
	return &SmsHandler{service: service}
}

// ChannelList handles GET /admin/api/sms/channel/list.
func (h *SmsHandler) ChannelList(c *router.Context) {
	res, err := h.service.ChannelList(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelCreate handles POST /admin/api/sms/channel/create.
func (h *SmsHandler) ChannelCreate(c *router.Context) {
	var in adminreq.SmsChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ChannelCreate(c.Request.Context(), c.Identity(), smsChannelInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelUpdate handles POST /admin/api/sms/channel/update.
func (h *SmsHandler) ChannelUpdate(c *router.Context) {
	var in adminreq.SmsChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ChannelUpdate(c.Request.Context(), c.Identity(), smsChannelInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelDelete handles POST /admin/api/sms/channel/delete?id=.
func (h *SmsHandler) ChannelDelete(c *router.Context) {
	if err := h.service.ChannelDelete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// ChannelSetDefault handles POST /admin/api/sms/channel/set-default.
func (h *SmsHandler) ChannelSetDefault(c *router.Context) {
	var in adminreq.SmsChannelIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.ChannelSetDefault(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// TemplatePage handles GET /admin/api/sms/template/page.
func (h *SmsHandler) TemplatePage(c *router.Context) {
	res, err := h.service.TemplatePage(c.Request.Context(), c.Identity(), database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// TemplateCreate handles POST /admin/api/sms/template/create.
func (h *SmsHandler) TemplateCreate(c *router.Context) {
	var in adminreq.SmsTemplateSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TemplateCreate(c.Request.Context(), c.Identity(), smsTemplateInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TemplateUpdate handles POST /admin/api/sms/template/update.
func (h *SmsHandler) TemplateUpdate(c *router.Context) {
	var in adminreq.SmsTemplateSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TemplateUpdate(c.Request.Context(), c.Identity(), smsTemplateInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TemplateDelete handles POST /admin/api/sms/template/delete?id=.
func (h *SmsHandler) TemplateDelete(c *router.Context) {
	if err := h.service.TemplateDelete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// TemplateTestSend handles POST /admin/api/sms/template/test-send.
func (h *SmsHandler) TemplateTestSend(c *router.Context) {
	var in adminreq.SmsTemplateTestSendRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TestSend(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ChannelId.Uint64(), 10), in.Scene, in.Phone, in.Params)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// LogPage handles GET /admin/api/sms/log/page.
func (h *SmsHandler) LogPage(c *router.Context) {
	q := smssvc.LogQuery{
		Query: database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Scene: c.Query("scene"),
		Phone: c.Query("phone"),
	}
	if raw := strings.TrimSpace(c.Query("channel_id")); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Fail(shared.BadRequest("无效的渠道 ID"))
			return
		}
		q.ChannelId = id
	}
	res, err := h.service.LogPage(c.Request.Context(), c.Identity(), q)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

func smsChannelInput(in adminreq.SmsChannelSaveRequest) smssvc.ChannelInput {
	return smssvc.ChannelInput{
		ID: in.ID.Uint64(), Name: in.Name, Provider: in.Provider, AppId: in.AppId, AccessKey: in.AccessKey,
		SecretKey: in.SecretKey, SignName: in.SignName, IsDefault: in.IsDefault, Status: in.Status, Remark: in.Remark,
	}
}

func smsTemplateInput(in adminreq.SmsTemplateSaveRequest) smssvc.TemplateInput {
	return smssvc.TemplateInput{
		ID: in.ID.Uint64(), ChannelId: in.ChannelId.Uint64(), Scene: in.Scene, SceneName: in.SceneName,
		TemplateId: in.TemplateId, Content: in.Content, ParamsJson: in.ParamsJson, Status: in.Status, Remark: in.Remark,
	}
}
