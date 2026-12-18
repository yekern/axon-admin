package models

import (
	"github.com/yekern/axon/database"
)

// AdminRole 是管理后台角色模型（软删 + 雪花/自增主键见 database.Model）。
type AdminRole struct {
	database.Model
	Name      string `gorm:"column:name;size:64;not null" json:"name"`
	Code      string `gorm:"column:code;size:64;not null" json:"code"`
	Status    string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark    string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
	DataScope string `gorm:"column:data_scope;size:32;not null;default:all" json:"data_scope"`
}
