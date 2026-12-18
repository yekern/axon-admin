package models

import "github.com/yekern/axon/database"

// AdminAuditLog 是管理后台操作/登录审计日志模型。
type AdminAuditLog struct {
	database.Model
	Module    string `gorm:"column:module;size:64;not null;default:''" json:"module"`
	Action    string `gorm:"column:action;size:128;not null;default:''" json:"action"`
	Method    string `gorm:"column:method;size:16;not null;default:''" json:"method"`
	Path      string `gorm:"column:path;size:255;not null;default:''" json:"path"`
	UserId    string `gorm:"column:user_id;size:64;not null;default:''" json:"user_id"`
	Username  string `gorm:"column:username;size:64;not null;default:''" json:"username"`
	Guard     string `gorm:"column:guard;size:32;not null;default:''" json:"guard"`
	IP        string `gorm:"column:ip;size:64;not null;default:''" json:"ip"`
	IPRegion  string `gorm:"column:ip_region;size:64;not null;default:''" json:"ip_region"`
	UserAgent string `gorm:"column:user_agent;size:512;not null;default:''" json:"user_agent"`
	Browser   string `gorm:"column:browser;size:64;not null;default:''" json:"browser"`
	OS        string `gorm:"column:os;size:64;not null;default:''" json:"os"`
	ReqBody   string `gorm:"column:req_body" json:"req_body"`
	RespBody  string `gorm:"column:resp_body" json:"resp_body"`
	RespCode  int    `gorm:"column:resp_code;not null;default:0" json:"resp_code"`
	Success   string `gorm:"column:success;size:1;not null;default:Y" json:"success"`
	CostMs    int64  `gorm:"column:cost_ms;not null;default:0" json:"cost_ms"`
}

// TableName pins the singular table name used by migrations.
func (AdminAuditLog) TableName() string { return "admin_audit_log" }
