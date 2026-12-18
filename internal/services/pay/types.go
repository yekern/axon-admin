// Package pay 实现支付渠道配置(微信支付/支付宝/Mock)、密钥加密脱敏与配置自检。
package pay

const maskedSecret = "********"

var driverNames = map[string]string{
	"wechat": "微信支付",
	"alipay": "支付宝",
	"mock":   "Mock(开发测试)",
}

// ChannelItem 是支付渠道列表项(密钥/私钥已脱敏)。
type ChannelItem struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Driver             string `json:"driver"`
	DriverName         string `json:"driver_name"`
	Status             string `json:"status"`
	AppId              string `json:"app_id"`
	MchId              string `json:"mch_id"`
	ApiV3Key           string `json:"api_v3_key"`
	MerchantSerialNo   string `json:"merchant_serial_no"`
	MerchantPrivateKey string `json:"merchant_private_key"`
	AppPrivateKey      string `json:"app_private_key"`
	AlipayPublicKey    string `json:"alipay_public_key"`
	Gateway            string `json:"gateway"`
	NotifyUrl          string `json:"notify_url"`
	Remark             string `json:"remark"`
	CreatedAt          int64  `json:"created_at"`
	UpdatedAt          int64  `json:"updated_at"`
}

// SaveInput 是新增/更新支付渠道的业务入参。
type SaveInput struct {
	ID                 uint64
	Name               string
	Driver             string
	Status             string
	AppId              string
	MchId              string
	ApiV3Key           string
	MerchantSerialNo   string
	MerchantPrivateKey string
	AppPrivateKey      string
	AlipayPublicKey    string
	Gateway            string
	NotifyUrl          string
	Remark             string
}
