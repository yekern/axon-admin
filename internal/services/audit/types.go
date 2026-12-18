// Package audit 提供管理后台操作与登录审计日志查询/导出。
package audit

import "github.com/yekern/axon/database"

// Item 是审计日志列表项。
type Item struct {
	ID        string `json:"id"`
	Module    string `json:"module"`
	Action    string `json:"action"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	UserId    string `json:"user_id"`
	Username  string `json:"username"`
	Guard     string `json:"guard"`
	IP        string `json:"ip"`
	IPRegion  string `json:"ip_region"`
	UserAgent string `json:"user_agent"`
	Browser   string `json:"browser"`
	OS        string `json:"os"`
	ReqBody   string `json:"req_body"`
	RespBody  string `json:"resp_body"`
	RespCode  int    `json:"resp_code"`
	Success   string `json:"success"`
	CostMs    int64  `json:"cost_ms"`
	CreatedAt int64  `json:"created_at"`
}

// Query 是审计日志筛选条件。
type Query struct {
	database.Query
	Module    string
	Username  string
	Action    string
	Success   string
	Path      string
	StartAt   int64
	EndAt     int64
	LoginOnly bool
}
