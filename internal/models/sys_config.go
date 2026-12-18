package models

import (
	"github.com/yekern/axon/database"
)

// SysConfig 是系统配置/客户端配置键值模型（软删 + 雪花/自增主键见 database.Model）。
type SysConfig struct {
	database.Model
	ConfigKey     string `gorm:"column:config_key;size:128;not null" json:"config_key"`
	ConfigValue   string `gorm:"column:config_value" json:"config_value"`
	ValueType     string `gorm:"column:value_type;size:16;not null;default:string" json:"value_type"`
	ClientVisible string `gorm:"column:client_visible;size:1;not null;default:N" json:"client_visible"`
	Name          string `gorm:"column:name;size:128;not null;default:''" json:"name"`
	Remark        string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}
