package models

import "github.com/yekern/axon/database"

// AdminCronTask 是定时任务模型(软删 + 雪花主键)。
type AdminCronTask struct {
	database.Model
	Name       string `gorm:"column:name;size:64;not null" json:"name"`
	Expression string `gorm:"column:expression;size:64;not null" json:"expression"`
	Executor   string `gorm:"column:executor;size:16;not null;default:http" json:"executor"`
	Action     string `gorm:"column:action;size:128;not null;default:''" json:"action"`
	TargetUrl  string `gorm:"column:target_url;size:500;not null;default:''" json:"target_url"`
	Method     string `gorm:"column:method;size:16;not null;default:GET" json:"method"`
	Headers    string `gorm:"column:headers" json:"headers"`
	Body       string `gorm:"column:body" json:"body"`
	Timeout    int    `gorm:"column:timeout;not null;default:30" json:"timeout"`
	Status     string `gorm:"column:status;size:1;not null;default:Y" json:"status"`
	Remark     string `gorm:"column:remark;size:255;not null;default:''" json:"remark"`
	LastRunAt  int64  `gorm:"column:last_run_at;not null;default:0" json:"last_run_at"`
	LastResult string `gorm:"column:last_result;size:16;not null;default:''" json:"last_result"`
	LastError  string `gorm:"column:last_error;size:512;not null;default:''" json:"last_error"`
	NextRunAt  int64  `gorm:"column:next_run_at;not null;default:0" json:"next_run_at"`
}

// TableName pins the singular table name used by migrations.
func (AdminCronTask) TableName() string { return "admin_cron_task" }
