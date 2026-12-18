package admin

import (
	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	notifysvc "axon-admin/internal/services/notify"
)

// NotifyHandler 处理站内通知铃铛、通知管理与外发告警接口。
type NotifyHandler struct {
	service *notifysvc.Service
}

// NewNotifyHandler constructs NotifyHandler.
func NewNotifyHandler(service *notifysvc.Service) *NotifyHandler {
	return &NotifyHandler{service: service}
}

// List handles GET /admin/api/notify/list.
func (h *NotifyHandler) List(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity(), database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Unread handles GET /admin/api/notify/unread.
func (h *NotifyHandler) Unread(c *router.Context) {
	res, err := h.service.Unread(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Read handles POST /admin/api/notify/read.
func (h *NotifyHandler) Read(c *router.Context) {
	var in adminreq.NotifyReadRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.NotifyRead(c.Request.Context(), c.Identity(), in.ID, in.All); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Page handles GET /admin/api/notify/page.
func (h *NotifyHandler) Page(c *router.Context) {
	res, err := h.service.Page(c.Request.Context(), c.Identity(), database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// Create handles POST /admin/api/notify/create.
func (h *NotifyHandler) Create(c *router.Context) {
	var in adminreq.NotifyCreateRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), notifysvc.CreateInput{
		Title: in.Title, Content: in.Content, Level: in.Level, Module: in.Module, Link: in.Link,
	}, c.GetHeader("Idempotency-Key"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// AlertGet handles GET /admin/api/notify/alert.
func (h *NotifyHandler) AlertGet(c *router.Context) {
	res, err := h.service.AlertGet(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// AlertSave handles POST /admin/api/notify/alert.
func (h *NotifyHandler) AlertSave(c *router.Context) {
	var in adminreq.NotifyAlertSaveRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.AlertSave(c.Request.Context(), c.Identity(), notifysvc.AlertSaveInput{
		Enabled: in.Enabled, MinLevel: in.MinLevel, EmailEnabled: in.EmailEnabled,
		EmailRecipients: in.EmailRecipients, WebhookEnabled: in.WebhookEnabled,
		WebhookURL: in.WebhookURL, WebhookSecret: in.WebhookSecret, ClearWebhookSecret: in.ClearWebhookSecret,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}
