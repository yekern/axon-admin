package models

import (
	"github.com/yekern/axon/database"
)

// SysDictItem 是数据字典条目模型（软删 + 雪花/自增主键见 database.Model）。
type SysDictItem struct {
	database.Model
	DictType  string `gorm:"column:dict_type;size:64;not null" json:"dict_type"`
	Label     string `gorm:"column:label;size:64;not null" json:"label"`
	LabelI18n string `gorm:"column:label_i18n" json:"label_i18n"`
	ItemValue string `gorm:"column:item_value;size:64;not null" json:"item_value"`
	Sort      int    `gorm:"column:sort;not null;default:0" json:"sort"`
	Status    string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark    string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}
