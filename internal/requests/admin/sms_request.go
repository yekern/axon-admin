package admin

import "github.com/yekern/axon/router"

// SmsChannelSaveRequest 是短信渠道新增/更新请求。
type SmsChannelSaveRequest struct {
	ID        FlexID `json:"id"`
	Name      string `json:"name" validate:"required,max=64"`
	Provider  string `json:"provider" validate:"required,oneof=aliyun tencent mock"`
	AppId     string `json:"app_id" validate:"max=64"`
	AccessKey string `json:"access_key" validate:"max=255"`
	SecretKey string `json:"secret_key" validate:"max=512"`
	SignName  string `json:"sign_name" validate:"max=64"`
	IsDefault string `json:"is_default" validate:"omitempty,oneof=Y N"`
	Status    string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark    string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *SmsChannelSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// SmsChannelIDRequest 是设为默认渠道请求。
type SmsChannelIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *SmsChannelIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// SmsTemplateSaveRequest 是短信模版新增/更新请求。
type SmsTemplateSaveRequest struct {
	ID         FlexID `json:"id"`
	ChannelId  FlexID `json:"channel_id" validate:"required"`
	Scene      string `json:"scene" validate:"required,max=64"`
	SceneName  string `json:"scene_name" validate:"required,max=128"`
	TemplateId string `json:"template_id" validate:"required,max=128"`
	Content    string `json:"content"`
	ParamsJson string `json:"params_json"`
	Status     string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark     string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *SmsTemplateSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// SmsTemplateTestSendRequest 是测试发送短信请求。
type SmsTemplateTestSendRequest struct {
	ChannelId FlexID            `json:"channel_id" validate:"required"`
	Scene     string            `json:"scene" validate:"required,max=64"`
	Phone     string            `json:"phone" validate:"required,max=32"`
	Params    map[string]string `json:"params"`
}

// Bind binds and validates the request.
func (r *SmsTemplateTestSendRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
