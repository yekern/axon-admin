package admin

import "github.com/yekern/axon/router"

// NotifyCreateRequest 是 notify/create 请求 DTO。
type NotifyCreateRequest struct {
	Title   string `json:"title" validate:"required,max=200"`
	Content string `json:"content" validate:"max=2000"`
	Level   string `json:"level" validate:"omitempty,oneof=info success warning error"`
	Module  string `json:"module" validate:"max=64"`
	Link    string `json:"link" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *NotifyCreateRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// NotifyReadRequest 是 notify/read 请求 DTO。
type NotifyReadRequest struct {
	ID  string `json:"id"`
	All bool   `json:"all"`
}

// Bind binds and validates the request.
func (r *NotifyReadRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// NotifyAlertSaveRequest 是 notify/alert 保存请求 DTO。
type NotifyAlertSaveRequest struct {
	Enabled            bool     `json:"enabled"`
	MinLevel           string   `json:"min_level" validate:"required,oneof=info success warning error"`
	EmailEnabled       bool     `json:"email_enabled"`
	EmailRecipients    []string `json:"email_recipients"`
	WebhookEnabled     bool     `json:"webhook_enabled"`
	WebhookURL         string   `json:"webhook_url" validate:"max=512"`
	WebhookSecret      string   `json:"webhook_secret" validate:"max=256"`
	ClearWebhookSecret bool     `json:"clear_webhook_secret"`
}

// Bind binds and validates the request.
func (r *NotifyAlertSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
