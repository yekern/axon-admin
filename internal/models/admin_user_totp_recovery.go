package models

import "github.com/yekern/axon/database"

// AdminUserTotpRecovery 是两步验证恢复码(仅存哈希，一次性消费)。
type AdminUserTotpRecovery struct {
	database.Model
	UserId   uint64 `gorm:"column:user_id;not null;index" json:"user_id"`
	CodeHash string `gorm:"column:code_hash;size:64;not null" json:"-"`
}

// TableName pins the singular table name used by migrations.
func (AdminUserTotpRecovery) TableName() string { return "admin_user_totp_recovery" }
