// Package cron 实现管理后台动态定时任务:表达式校验、到期调度、HTTP/内置动作执行与执行日志。
package cron

import (
	"context"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
)

// Action 是内置动作。
type Action struct {
	Name string                                                 `json:"name"`
	Desc string                                                 `json:"desc"`
	Run  func(ctx context.Context, app *axon.Application) error `json:"-"`
}

// ActionItem 是内置动作列表项。
type ActionItem struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
}

// TaskItem 是任务列表项。
type TaskItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Expression   string `json:"expression"`
	Executor     string `json:"executor"`
	ExecutorName string `json:"executor_name"`
	Action       string `json:"action"`
	TargetUrl    string `json:"target_url"`
	Method       string `json:"method"`
	Headers      string `json:"headers"`
	Body         string `json:"body"`
	Timeout      int    `json:"timeout"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
	LastRunAt    int64  `json:"last_run_at"`
	LastResult   string `json:"last_result"`
	LastError    string `json:"last_error"`
	NextRunAt    int64  `json:"next_run_at"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
}

// LogItem 是执行日志项。
type LogItem struct {
	ID          string `json:"id"`
	TaskId      string `json:"task_id"`
	TaskName    string `json:"task_name"`
	TraceId     string `json:"trace_id"`
	TriggerType string `json:"trigger_type"`
	Status      string `json:"status"`
	HttpCode    int    `json:"http_code"`
	Error       string `json:"error"`
	CostMs      int64  `json:"cost_ms"`
	StartedAt   int64  `json:"started_at"`
	FinishedAt  int64  `json:"finished_at"`
}

// RunResult 是手动执行任务的结果。
type RunResult struct {
	Status string `json:"status"`
	Error  string `json:"error"`
	CostMs int64  `json:"cost_ms"`
	LogId  string `json:"log_id"`
}

// TaskQuery 是任务分页筛选。
type TaskQuery struct {
	database.Query
	Name     string
	Executor string
	Status   string
}

// LogQuery 是日志分页筛选。
type LogQuery struct {
	database.Query
	TaskId   uint64
	TaskName string
	Status   string
}

// TaskInput 是任务保存入参。
type TaskInput struct {
	ID         uint64
	Name       string
	Expression string
	Executor   string
	Action     string
	TargetUrl  string
	Method     string
	Headers    string
	Body       string
	Timeout    int
	Status     string
	Remark     string
}
