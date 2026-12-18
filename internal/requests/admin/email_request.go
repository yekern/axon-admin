package admin

import "github.com/yekern/axon/router"

// EmailChannelSaveRequest 是邮件渠道新增/更新请求。
type EmailChannelSaveRequest struct {
	ID         FlexID `json:"id"`
	Name       string `json:"name" validate:"required,max=64"`
	Provider   string `json:"provider" validate:"required,oneof=smtp mock"`
	Host       string `json:"host" validate:"max=255"`
	Port       int    `json:"port"`
	Username   string `json:"username" validate:"max=255"`
	Password   string `json:"password" validate:"max=512"`
	Encryption string `json:"encryption" validate:"omitempty,oneof=ssl tls none"`
	FromName   string `json:"from_name" validate:"max=128"`
	FromEmail  string `json:"from_email" validate:"required,max=255"`
	IsDefault  string `json:"is_default" validate:"omitempty,oneof=Y N"`
	Status     string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark     string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *EmailChannelSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// EmailChannelIDRequest 是设为默认渠道请求。
type EmailChannelIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *EmailChannelIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// EmailTemplateSaveRequest 是邮件模版新增/更新请求。
type EmailTemplateSaveRequest struct {
	ID        FlexID `json:"id"`
	Scene     string `json:"scene" validate:"required,max=64"`
	SceneName string `json:"scene_name" validate:"required,max=128"`
	Subject   string `json:"subject" validate:"required,max=255"`
	Content   string `json:"content"`
	Status    string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark    string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *EmailTemplateSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// EmailTemplatePreviewRequest 是模版预览请求。
type EmailTemplatePreviewRequest struct {
	TemplateID string            `json:"template_id" validate:"required,max=64"`
	Params     map[string]string `json:"params"`
}

// Bind binds and validates the request.
func (r *EmailTemplatePreviewRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// EmailTemplateTestSendRequest 是测试发送邮件请求。
type EmailTemplateTestSendRequest struct {
	TemplateID string            `json:"template_id" validate:"required,max=64"`
	ChannelID  string            `json:"channel_id" validate:"max=64"`
	ToEmail    string            `json:"to_email" validate:"required,max=255"`
	Params     map[string]string `json:"params"`
}

// Bind binds and validates the request.
func (r *EmailTemplateTestSendRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
