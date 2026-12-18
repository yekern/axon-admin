package admin

import (
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	emailsvc "axon-admin/internal/services/email"
	"axon-admin/internal/shared"
)

// EmailHandler 处理邮件渠道、模版、预览/测试发送与日志接口。
type EmailHandler struct {
	service *emailsvc.Service
}

// NewEmailHandler constructs EmailHandler.
func NewEmailHandler(service *emailsvc.Service) *EmailHandler {
	return &EmailHandler{service: service}
}

// ChannelList handles GET /admin/api/email/channel/list.
func (h *EmailHandler) ChannelList(c *router.Context) {
	res, err := h.service.ChannelList(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelCreate handles POST /admin/api/email/channel/create.
func (h *EmailHandler) ChannelCreate(c *router.Context) {
	var in adminreq.EmailChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ChannelCreate(c.Request.Context(), c.Identity(), emailChannelInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelUpdate handles POST /admin/api/email/channel/update.
func (h *EmailHandler) ChannelUpdate(c *router.Context) {
	var in adminreq.EmailChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ChannelUpdate(c.Request.Context(), c.Identity(), emailChannelInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ChannelDelete handles POST /admin/api/email/channel/delete?id=.
func (h *EmailHandler) ChannelDelete(c *router.Context) {
	if err := h.service.ChannelDelete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// ChannelSetDefault handles POST /admin/api/email/channel/set-default.
func (h *EmailHandler) ChannelSetDefault(c *router.Context) {
	var in adminreq.EmailChannelIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.ChannelSetDefault(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// TemplatePage handles GET /admin/api/email/template/page.
func (h *EmailHandler) TemplatePage(c *router.Context) {
	res, err := h.service.TemplatePage(c.Request.Context(), c.Identity(), database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// TemplateCreate handles POST /admin/api/email/template/create.
func (h *EmailHandler) TemplateCreate(c *router.Context) {
	var in adminreq.EmailTemplateSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TemplateCreate(c.Request.Context(), c.Identity(), emailTemplateInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TemplateUpdate handles POST /admin/api/email/template/update.
func (h *EmailHandler) TemplateUpdate(c *router.Context) {
	var in adminreq.EmailTemplateSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TemplateUpdate(c.Request.Context(), c.Identity(), emailTemplateInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TemplateDelete handles POST /admin/api/email/template/delete?id=.
func (h *EmailHandler) TemplateDelete(c *router.Context) {
	if err := h.service.TemplateDelete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// TemplatePreview handles POST /admin/api/email/template/preview.
func (h *EmailHandler) TemplatePreview(c *router.Context) {
	var in adminreq.EmailTemplatePreviewRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Preview(c.Request.Context(), c.Identity(), in.TemplateID, in.Params)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TemplateTestSend handles POST /admin/api/email/template/test-send.
func (h *EmailHandler) TemplateTestSend(c *router.Context) {
	var in adminreq.EmailTemplateTestSendRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TestSend(c.Request.Context(), c.Identity(), in.TemplateID, in.ChannelID, in.ToEmail, in.Params)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// LogPage handles GET /admin/api/email/log/page.
func (h *EmailHandler) LogPage(c *router.Context) {
	q := emailsvc.LogQuery{
		Query:   database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Scene:   c.Query("scene"),
		ToEmail: c.Query("to_email"),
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

func emailChannelInput(in adminreq.EmailChannelSaveRequest) emailsvc.ChannelInput {
	return emailsvc.ChannelInput{
		ID: in.ID.Uint64(), Name: in.Name, Provider: in.Provider, Host: in.Host, Port: in.Port,
		Username: in.Username, Password: in.Password, Encryption: in.Encryption,
		FromName: in.FromName, FromEmail: in.FromEmail, IsDefault: in.IsDefault, Status: in.Status, Remark: in.Remark,
	}
}

func emailTemplateInput(in adminreq.EmailTemplateSaveRequest) emailsvc.TemplateInput {
	return emailsvc.TemplateInput{
		ID: in.ID.Uint64(), Scene: in.Scene, SceneName: in.SceneName, Subject: in.Subject,
		Content: in.Content, Status: in.Status, Remark: in.Remark,
	}
}
