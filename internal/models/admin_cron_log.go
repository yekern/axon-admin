package models

import "github.com/yekern/axon/database"

// AdminCronLog 是定时任务执行日志模型。
type AdminCronLog struct {
	database.Model
	TaskId      uint64 `gorm:"column:task_id;not null;default:0" json:"task_id"`
	TaskName    string `gorm:"column:task_name;size:64;not null;default:''" json:"task_name"`
	TraceId     string `gorm:"column:trace_id;size:64;not null;default:''" json:"trace_id"`
	TriggerType string `gorm:"column:trigger_type;size:16;not null;default:schedule" json:"trigger_type"`
	Status      string `gorm:"column:status;size:16;not null;default:''" json:"status"`
	HttpCode    int    `gorm:"column:http_code;not null;default:0" json:"http_code"`
	Error       string `gorm:"column:error;size:1024;not null;default:''" json:"error"`
	CostMs      int64  `gorm:"column:cost_ms;not null;default:0" json:"cost_ms"`
	StartedAt   int64  `gorm:"column:started_at;not null;default:0" json:"started_at"`
	FinishedAt  int64  `gorm:"column:finished_at;not null;default:0" json:"finished_at"`
}

// TableName pins the singular table name used by migrations.
func (AdminCronLog) TableName() string { return "admin_cron_log" }
