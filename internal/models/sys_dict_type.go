package models

import (
	"github.com/yekern/axon/database"
)

// SysDictType 是数据字典类型模型（软删 + 雪花/自增主键见 database.Model）。
type SysDictType struct {
	database.Model
	TypeKey  string `gorm:"column:type_key;size:64;not null" json:"type_key"`
	Name     string `gorm:"column:name;size:64;not null" json:"name"`
	NameI18n string `gorm:"column:name_i18n" json:"name_i18n"`
	Remark   string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
	Status   string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
}
