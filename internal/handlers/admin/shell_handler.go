package admin

import (
	"github.com/yekern/axon/router"

	shellsvc "axon-admin/internal/services/shell"
)

// ShellHandler 提供后台壳接口：工作台总览。
type ShellHandler struct {
	service *shellsvc.Service
}

// NewShellHandler constructs ShellHandler.
func NewShellHandler(service *shellsvc.Service) *ShellHandler {
	return &ShellHandler{service: service}
}

// Overview handles GET /admin/api/dashboard/overview.
func (h *ShellHandler) Overview(c *router.Context) {
	res, err := h.service.Overview(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}
