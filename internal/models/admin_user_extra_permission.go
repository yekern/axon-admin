package models

import "time"

// AdminUserExtraPermission 是角色之外临时授予用户的按钮权限（联合主键）。
// ExpiresAt=0 表示永久；否则为 Unix 秒。权限解析时仅计入未过期记录。
type AdminUserExtraPermission struct {
	UserId    uint64    `gorm:"column:user_id;primaryKey" json:"user_id"`
	MenuId    uint64    `gorm:"column:menu_id;primaryKey" json:"menu_id"`
	ExpiresAt int64     `gorm:"column:expires_at;not null;default:0" json:"expires_at"`
	Reason    string    `gorm:"column:reason;size:255;not null;default:''" json:"reason"`
	CreatedBy uint64    `gorm:"column:created_by;not null;default:0" json:"created_by"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// TableName pins the singular table name used by migrations.
func (AdminUserExtraPermission) TableName() string { return "admin_user_extra_permission" }
