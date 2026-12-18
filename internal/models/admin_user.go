package models

import (
	"github.com/yekern/axon/database"
)

// AdminUser 是管理后台账号模型（软删 + 雪花/自增主键见 database.Model）。
type AdminUser struct {
	database.Model
	Username     string `gorm:"column:username;size:64;not null" json:"username"`
	PasswordHash string `gorm:"column:password_hash;size:255;not null" json:"-"`
	Nickname     string `gorm:"column:nickname;size:64;not null;default:''" json:"nickname"`
	Avatar       string `gorm:"column:avatar;size:512;not null;default:''" json:"avatar"`
	Email        string `gorm:"column:email;size:128;not null;default:''" json:"email"`
	Mobile       string `gorm:"column:mobile;size:32;not null;default:''" json:"mobile"`
	Status       string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	ExpiresAt    int64  `gorm:"column:expires_at;not null;default:0" json:"expires_at"`
	LastLoginAt  int64  `gorm:"column:last_login_at;not null;default:0" json:"last_login_at"`
	LastLoginIp  string `gorm:"column:last_login_ip;size:64;not null;default:''" json:"last_login_ip"`
}
