package models

import "github.com/yekern/axon/database"

// EmailChannel 是邮件发送渠道模型(密码加密存储)。
type EmailChannel struct {
	database.Model
	Name       string `gorm:"column:name;size:64;not null" json:"name"`
	Provider   string `gorm:"column:provider;size:16;not null;default:smtp" json:"provider"`
	Host       string `gorm:"column:host;size:255;not null;default:''" json:"host"`
	Port       int    `gorm:"column:port;not null;default:465" json:"port"`
	Username   string `gorm:"column:username;size:255;not null;default:''" json:"username"`
	Password   string `gorm:"column:password;size:1024;not null;default:''" json:"password"`
	Encryption string `gorm:"column:encryption;size:16;not null;default:ssl" json:"encryption"`
	FromName   string `gorm:"column:from_name;size:128;not null;default:''" json:"from_name"`
	FromEmail  string `gorm:"column:from_email;size:255;not null;default:''" json:"from_email"`
	IsDefault  string `gorm:"column:is_default;size:1;not null;default:N" json:"is_default"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark     string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (EmailChannel) TableName() string { return "sys_email_channel" }
