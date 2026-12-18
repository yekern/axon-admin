package models

import "github.com/yekern/axon/database"

// SysNotify 是全员站内通知(广播)模型。
type SysNotify struct {
	database.Model
	Title       string `gorm:"column:title;size:200;not null" json:"title"`
	Content     string `gorm:"column:content" json:"content"`
	Level       string `gorm:"column:level;size:16;not null;default:info" json:"level"`
	Module      string `gorm:"column:module;size:64;not null;default:''" json:"module"`
	Link        string `gorm:"column:link;size:255;not null;default:''" json:"link"`
	CreatedBy   string `gorm:"column:created_by;size:64;not null;default:''" json:"created_by"`
	CreatedById uint64 `gorm:"column:created_by_id;not null;default:0" json:"created_by_id"`
}

// TableName pins the singular table name used by migrations.
func (SysNotify) TableName() string { return "sys_notify" }
