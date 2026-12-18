package models

import "github.com/yekern/axon/database"

// SmsLog 是短信发送日志模型。
type SmsLog struct {
	database.Model
	ChannelId   uint64 `gorm:"column:channel_id;not null;default:0" json:"channel_id"`
	ChannelName string `gorm:"column:channel_name;size:64;not null;default:''" json:"channel_name"`
	Provider    string `gorm:"column:provider;size:16;not null;default:''" json:"provider"`
	Scene       string `gorm:"column:scene;size:64;not null;default:''" json:"scene"`
	Phone       string `gorm:"column:phone;size:32;not null;default:''" json:"phone"`
	TemplateId  string `gorm:"column:template_id;size:128;not null;default:''" json:"template_id"`
	ParamsJson  string `gorm:"column:params_json" json:"params_json"`
	Success     string `gorm:"column:success;size:1;not null;default:N" json:"success"`
	MessageId   string `gorm:"column:message_id;size:128;not null;default:''" json:"message_id"`
	ErrorMsg    string `gorm:"column:error_msg;size:1024;not null;default:''" json:"error_msg"`
}

// TableName pins the singular table name used by migrations.
func (SmsLog) TableName() string { return "sys_sms_log" }
