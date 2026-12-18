package models

import "github.com/yekern/axon/database"

// OauthChannel 是三方登录渠道模型(密钥字段加密存储)。
type OauthChannel struct {
	database.Model
	Name       string `gorm:"column:name;size:64;not null" json:"name"`
	Driver     string `gorm:"column:driver;size:16;not null" json:"driver"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	AppId      string `gorm:"column:app_id;size:128;not null;default:''" json:"app_id"`
	AppSecret  string `gorm:"column:app_secret;size:1024;not null;default:''" json:"app_secret"`
	PrivateKey string `gorm:"column:private_key" json:"private_key"`
	ExtraJson  string `gorm:"column:extra_json" json:"extra_json"`
	Remark     string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (OauthChannel) TableName() string { return "sys_oauth_channel" }
