package models

import "github.com/yekern/axon/database"

// SmsChannel 是短信发送渠道模型(密钥加密存储)。
type SmsChannel struct {
	database.Model
	Name      string `gorm:"column:name;size:64;not null" json:"name"`
	Provider  string `gorm:"column:provider;size:16;not null;default:aliyun" json:"provider"`
	AppId     string `gorm:"column:app_id;size:64;not null;default:''" json:"app_id"`
	AccessKey string `gorm:"column:access_key;size:255;not null;default:''" json:"access_key"`
	SecretKey string `gorm:"column:secret_key;size:1024;not null;default:''" json:"secret_key"`
	SignName  string `gorm:"column:sign_name;size:64;not null;default:''" json:"sign_name"`
	IsDefault string `gorm:"column:is_default;size:1;not null;default:N" json:"is_default"`
	Status    string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark    string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (SmsChannel) TableName() string { return "sys_sms_channel" }
