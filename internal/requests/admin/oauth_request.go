package admin

import "github.com/yekern/axon/router"

// OauthChannelSaveRequest 是三方登录渠道新增/更新请求。
type OauthChannelSaveRequest struct {
	ID         FlexID `json:"id"`
	Name       string `json:"name" validate:"required,max=64"`
	Driver     string `json:"driver" validate:"max=16"`
	Status     string `json:"status" validate:"omitempty,oneof=Y N"`
	AppId      string `json:"app_id" validate:"max=128"`
	AppSecret  string `json:"app_secret" validate:"max=8192"`
	PrivateKey string `json:"private_key" validate:"max=16384"`
	ExtraJson  string `json:"extra_json" validate:"max=8192"`
	Remark     string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *OauthChannelSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// OauthChannelIDRequest 是渠道自检请求。
type OauthChannelIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *OauthChannelIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
