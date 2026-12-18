package admin

import (
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	cronsvc "axon-admin/internal/services/cron"
	"axon-admin/internal/shared"
)

// CronHandler 处理定时任务与执行日志接口。
type CronHandler struct {
	service *cronsvc.Service
}

// NewCronHandler constructs CronHandler.
func NewCronHandler(service *cronsvc.Service) *CronHandler {
	return &CronHandler{service: service}
}

// Page handles GET /admin/api/cron/task/page.
func (h *CronHandler) Page(c *router.Context) {
	res, err := h.service.Page(c.Request.Context(), c.Identity(), cronsvc.TaskQuery{
		Query:    database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Name:     c.Query("name"),
		Executor: c.Query("executor"),
		Status:   c.Query("status"),
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// Actions handles GET /admin/api/cron/task/actions.
func (h *CronHandler) Actions(c *router.Context) {
	res, err := h.service.Actions(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Create handles POST /admin/api/cron/task/create.
func (h *CronHandler) Create(c *router.Context) {
	var in adminreq.CronTaskSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), cronInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Update handles POST /admin/api/cron/task/update.
func (h *CronHandler) Update(c *router.Context) {
	var in adminreq.CronTaskSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), cronInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Delete handles POST /admin/api/cron/task/delete?id=.
func (h *CronHandler) Delete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Toggle handles POST /admin/api/cron/task/toggle.
func (h *CronHandler) Toggle(c *router.Context) {
	var in adminreq.CronTaskToggleRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Toggle(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10), in.Status); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Run handles POST /admin/api/cron/task/run.
func (h *CronHandler) Run(c *router.Context) {
	var in adminreq.CronTaskIDRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Run(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// LogPage handles GET /admin/api/cron/log/page.
func (h *CronHandler) LogPage(c *router.Context) {
	q := cronsvc.LogQuery{
		Query:    database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		TaskName: c.Query("task_name"),
		Status:   c.Query("status"),
	}
	if raw := strings.TrimSpace(c.Query("task_id")); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Fail(shared.BadRequest("无效的任务 ID"))
			return
		}
		q.TaskId = id
	}
	res, err := h.service.LogPage(c.Request.Context(), c.Identity(), q)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

func cronInput(in adminreq.CronTaskSaveRequest) cronsvc.TaskInput {
	return cronsvc.TaskInput{
		ID:         in.ID.Uint64(),
		Name:       in.Name,
		Expression: in.Expression,
		Executor:   in.Executor,
		Action:     in.Action,
		TargetUrl:  in.TargetUrl,
		Method:     in.Method,
		Headers:    in.Headers,
		Body:       in.Body,
		Timeout:    in.Timeout,
		Status:     in.Status,
		Remark:     in.Remark,
	}
}
