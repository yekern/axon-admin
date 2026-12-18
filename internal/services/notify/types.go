// Package notify 实现站内广播通知、已读状态与外发告警(Webhook/邮件)。
package notify

// Item 是通知列表条目。
type Item struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Level     string `json:"level"`
	Module    string `json:"module"`
	Link      string `json:"link"`
	CreatedAt int64  `json:"created_at"`
	IsRead    bool   `json:"is_read"`
	CreatedBy string `json:"created_by,omitempty"`
}

// InboxResult 是铃铛通知列表响应(含未读总数)。
type InboxResult struct {
	Items  []Item `json:"items"`
	Total  int64  `json:"total"`
	Unread int64  `json:"unread"`
}

// CountResult 是未读数响应。
type CountResult struct {
	Count int64 `json:"count"`
}

// CreateInput 是发布通知入参。
type CreateInput struct {
	Title   string
	Content string
	Level   string
	Module  string
	Link    string
}

// AlertSettings 是外发告警设置(secret 不回显)。
type AlertSettings struct {
	Enabled          bool     `json:"enabled"`
	MinLevel         string   `json:"min_level"`
	EmailEnabled     bool     `json:"email_enabled"`
	EmailRecipients  []string `json:"email_recipients"`
	WebhookEnabled   bool     `json:"webhook_enabled"`
	WebhookURL       string   `json:"webhook_url"`
	WebhookSecretSet bool     `json:"webhook_secret_set"`
}

// AlertSaveInput 是保存告警设置入参。
type AlertSaveInput struct {
	Enabled            bool
	MinLevel           string
	EmailEnabled       bool
	EmailRecipients    []string
	WebhookEnabled     bool
	WebhookURL         string
	WebhookSecret      string
	ClearWebhookSecret bool
}
