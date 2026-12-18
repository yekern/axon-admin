package models

import "github.com/yekern/axon/database"

// PayChannel 是支付渠道模型(密钥/私钥字段加密存储)。
type PayChannel struct {
	database.Model
	Name               string `gorm:"column:name;size:64;not null" json:"name"`
	Driver             string `gorm:"column:driver;size:16;not null" json:"driver"`
	Status             string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	AppId              string `gorm:"column:app_id;size:128;not null;default:''" json:"app_id"`
	MchId              string `gorm:"column:mch_id;size:128;not null;default:''" json:"mch_id"`
	ApiV3Key           string `gorm:"column:api_v3_key;size:1024;not null;default:''" json:"api_v3_key"`
	MerchantSerialNo   string `gorm:"column:merchant_serial_no;size:128;not null;default:''" json:"merchant_serial_no"`
	MerchantPrivateKey string `gorm:"column:merchant_private_key" json:"merchant_private_key"`
	AppPrivateKey      string `gorm:"column:app_private_key" json:"app_private_key"`
	AlipayPublicKey    string `gorm:"column:alipay_public_key" json:"alipay_public_key"`
	Gateway            string `gorm:"column:gateway;size:512;not null;default:''" json:"gateway"`
	NotifyUrl          string `gorm:"column:notify_url;size:512;not null;default:''" json:"notify_url"`
	Remark             string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (PayChannel) TableName() string { return "sys_pay_channel" }
