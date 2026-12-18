package admin

import "github.com/yekern/axon/router"

// PayChannelSaveRequest 是支付渠道新增/更新请求。
type PayChannelSaveRequest struct {
	ID                 FlexID `json:"id"`
	Name               string `json:"name" validate:"required,max=64"`
	Driver             string `json:"driver" validate:"max=16"`
	Status             string `json:"status" validate:"omitempty,oneof=Y N"`
	AppId              string `json:"app_id" validate:"max=128"`
	MchId              string `json:"mch_id" validate:"max=128"`
	ApiV3Key           string `json:"api_v3_key" validate:"max=4096"`
	MerchantSerialNo   string `json:"merchant_serial_no" validate:"max=128"`
	MerchantPrivateKey string `json:"merchant_private_key" validate:"max=16384"`
	AppPrivateKey      string `json:"app_private_key" validate:"max=16384"`
	AlipayPublicKey    string `json:"alipay_public_key" validate:"max=16384"`
	Gateway            string `json:"gateway" validate:"max=512"`
	NotifyUrl          string `json:"notify_url" validate:"max=512"`
	Remark             string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *PayChannelSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// PayChannelIDRequest 是支付渠道自检请求。
type PayChannelIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *PayChannelIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
