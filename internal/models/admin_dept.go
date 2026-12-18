package models

import (
	"github.com/yekern/axon/database"
)

// AdminDept 是管理后台部门模型（软删 + 雪花/自增主键见 database.Model）。
type AdminDept struct {
	database.Model
	ParentId uint64 `gorm:"column:parent_id;not null;default:0" json:"parent_id"`
	Name     string `gorm:"column:name;size:64;not null" json:"name"`
	LeaderId uint64 `gorm:"column:leader_id;not null;default:0" json:"leader_id"`
	Sort     int    `gorm:"column:sort;not null;default:0" json:"sort"`
	Status   string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
}
