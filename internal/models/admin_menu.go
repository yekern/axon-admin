package models

import (
	"github.com/yekern/axon/database"
)

// AdminMenu 是管理后台菜单/按钮权限模型（软删 + 雪花/自增主键见 database.Model）。
type AdminMenu struct {
	database.Model
	Pid        uint64 `gorm:"column:pid;not null;default:0" json:"pid"`
	Name       string `gorm:"column:name;size:64;not null" json:"name"`
	Title      string `gorm:"column:title;size:64;not null" json:"title"`
	TitleI18n  string `gorm:"column:title_i18n;type:text" json:"title_i18n"`
	Type       int    `gorm:"column:type;not null;default:0" json:"type"`
	Icon       string `gorm:"column:icon;size:128;not null;default:''" json:"icon"`
	Path       string `gorm:"column:path;size:255;not null;default:''" json:"path"`
	Component  string `gorm:"column:component;size:255;not null;default:''" json:"component"`
	Permission string `gorm:"column:permission;size:128;not null;default:''" json:"permission"`
	Sort       int    `gorm:"column:sort;not null;default:0" json:"sort"`
	IsVisible  string `gorm:"column:is_visible;size:1;not null;default:Y" json:"is_visible"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
}
