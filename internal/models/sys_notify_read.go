package models

import "time"

// SysNotifyRead 是用户通知已读状态(联合主键)。
type SysNotifyRead struct {
	UserId   uint64    `gorm:"column:user_id;primaryKey" json:"user_id"`
	NotifyId uint64    `gorm:"column:notify_id;primaryKey" json:"notify_id"`
	ReadAt   time.Time `gorm:"column:read_at;not null" json:"read_at"`
}

// TableName pins the singular table name used by migrations.
func (SysNotifyRead) TableName() string { return "sys_notify_read" }
