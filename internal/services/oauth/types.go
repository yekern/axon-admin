// Package oauth 实现三方登录渠道配置(微信/支付宝)、密钥加密脱敏与配置自检。
package oauth

const maskedSecret = "********"

var driverNames = map[string]string{
	"wechat": "微信",
	"alipay": "支付宝",
}

// ChannelItem 是三方登录渠道列表项(密钥/私钥/敏感 extra_json 已脱敏)。
type ChannelItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Driver     string `json:"driver"`
	DriverName string `json:"driver_name"`
	Status     string `json:"status"`
	AppId      string `json:"app_id"`
	AppSecret  string `json:"app_secret"`
	PrivateKey string `json:"private_key"`
	ExtraJson  string `json:"extra_json"`
	Remark     string `json:"remark"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

// SaveInput 是新增/更新渠道的业务入参。
type SaveInput struct {
	ID         uint64
	Name       string
	Driver     string
	Status     string
	AppId      string
	AppSecret  string
	PrivateKey string
	ExtraJson  string
	Remark     string
}
