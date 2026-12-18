package models

import "github.com/yekern/axon/database"

// EmailTemplate 是邮件模版模型(场景 -> 主题/HTML 正文)。
type EmailTemplate struct {
	database.Model
	Scene      string `gorm:"column:scene;size:64;not null" json:"scene"`
	SceneName  string `gorm:"column:scene_name;size:128;not null;default:''" json:"scene_name"`
	Subject    string `gorm:"column:subject;size:255;not null;default:''" json:"subject"`
	Content    string `gorm:"column:content" json:"content"`
	ParamsJson string `gorm:"column:params_json" json:"params_json"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark     string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (EmailTemplate) TableName() string { return "sys_email_template" }
