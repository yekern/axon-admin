package models

import "time"

// AdminUserTotp 是管理员两步验证(TOTP)绑定模型；ActivatedAt=0 表示绑定中。
type AdminUserTotp struct {
	UserId      uint64    `gorm:"column:user_id;primaryKey" json:"user_id"`
	SecretEnc   string    `gorm:"column:secret_enc;size:1024;not null" json:"-"`
	ActivatedAt int64     `gorm:"column:activated_at;not null;default:0" json:"activated_at"`
	CreatedAt   time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName pins the singular table name used by migrations.
func (AdminUserTotp) TableName() string { return "admin_user_totp" }
