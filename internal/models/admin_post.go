package models

import (
	"github.com/yekern/axon/database"
)

// AdminPost 是管理后台岗位模型（软删 + 雪花/自增主键见 database.Model）。
type AdminPost struct {
	database.Model
	Code   string `gorm:"column:code;size:64;not null" json:"code"`
	Name   string `gorm:"column:name;size:64;not null" json:"name"`
	Sort   int    `gorm:"column:sort;not null;default:0" json:"sort"`
	Status string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}
