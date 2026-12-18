package models

import "github.com/yekern/axon/database"

// EmailLog 是邮件发送日志模型。
type EmailLog struct {
	database.Model
	ChannelId   uint64 `gorm:"column:channel_id;not null;default:0" json:"channel_id"`
	ChannelName string `gorm:"column:channel_name;size:64;not null;default:''" json:"channel_name"`
	Provider    string `gorm:"column:provider;size:16;not null;default:''" json:"provider"`
	Scene       string `gorm:"column:scene;size:64;not null;default:''" json:"scene"`
	ToEmail     string `gorm:"column:to_email;size:255;not null;default:''" json:"to_email"`
	FromEmail   string `gorm:"column:from_email;size:255;not null;default:''" json:"from_email"`
	Subject     string `gorm:"column:subject;size:255;not null;default:''" json:"subject"`
	TemplateId  uint64 `gorm:"column:template_id;not null;default:0" json:"template_id"`
	ParamsJson  string `gorm:"column:params_json" json:"params_json"`
	Success     string `gorm:"column:success;size:1;not null;default:N" json:"success"`
	MessageId   string `gorm:"column:message_id;size:128;not null;default:''" json:"message_id"`
	ErrorMsg    string `gorm:"column:error_msg;size:1024;not null;default:''" json:"error_msg"`
}

// TableName pins the singular table name used by migrations.
func (EmailLog) TableName() string { return "sys_email_log" }
