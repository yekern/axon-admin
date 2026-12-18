package models

import "github.com/yekern/axon/database"

// SmsTemplate 是短信模版模型(渠道 + 场景 -> 厂商模版)。
type SmsTemplate struct {
	database.Model
	ChannelId  uint64 `gorm:"column:channel_id;not null;default:0" json:"channel_id"`
	Scene      string `gorm:"column:scene;size:64;not null" json:"scene"`
	SceneName  string `gorm:"column:scene_name;size:128;not null;default:''" json:"scene_name"`
	TemplateId string `gorm:"column:template_id;size:128;not null;default:''" json:"template_id"`
	Content    string `gorm:"column:content" json:"content"`
	ParamsJson string `gorm:"column:params_json" json:"params_json"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark     string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
}

// TableName pins the singular table name used by migrations.
func (SmsTemplate) TableName() string { return "sys_sms_template" }
