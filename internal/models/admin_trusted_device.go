package models

import "github.com/yekern/axon/database"

// AdminTrustedDevice 是「记住此设备」受信设备模型(仅存令牌哈希)。
type AdminTrustedDevice struct {
	database.Model
	UserId     uint64 `gorm:"column:user_id;not null;index" json:"user_id"`
	TokenHash  string `gorm:"column:token_hash;size:64;not null;uniqueIndex" json:"-"`
	Label      string `gorm:"column:label;size:128;not null;default:''" json:"label"`
	LastIp     string `gorm:"column:last_ip;size:64;not null;default:''" json:"last_ip"`
	LastSeenAt int64  `gorm:"column:last_seen_at;not null;default:0" json:"last_seen_at"`
	ExpiresAt  int64  `gorm:"column:expires_at;not null;default:0" json:"expires_at"`
}

// TableName pins the singular table name used by migrations.
func (AdminTrustedDevice) TableName() string { return "admin_user_trusted_device" }
