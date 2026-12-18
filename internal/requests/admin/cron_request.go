package admin

import "github.com/yekern/axon/router"

// CronTaskSaveRequest 是 cron/task/create 与 update 共用请求 DTO。
type CronTaskSaveRequest struct {
	ID         FlexID `json:"id"`
	Name       string `json:"name" validate:"required,max=64"`
	Expression string `json:"expression" validate:"required,max=64"`
	Executor   string `json:"executor" validate:"omitempty,oneof=http internal"`
	Action     string `json:"action" validate:"max=128"`
	TargetUrl  string `json:"target_url" validate:"max=500"`
	Method     string `json:"method" validate:"max=16"`
	Headers    string `json:"headers"`
	Body       string `json:"body"`
	Timeout    int    `json:"timeout"`
	Status     string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark     string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *CronTaskSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// CronTaskToggleRequest 是启停任务请求。
type CronTaskToggleRequest struct {
	ID     FlexID `json:"id" validate:"required"`
	Status string `json:"status" validate:"required,oneof=Y N"`
}

// Bind binds and validates the request.
func (r *CronTaskToggleRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// CronTaskIDRequest 是手动执行任务请求。
type CronTaskIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *CronTaskIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
