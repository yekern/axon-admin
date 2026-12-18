package admin

import (
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	deptsvc "axon-admin/internal/services/dept"
)

// DeptHandler 处理组织部门树接口。
type DeptHandler struct {
	service *deptsvc.Service
}

// NewDeptHandler constructs DeptHandler.
func NewDeptHandler(service *deptsvc.Service) *DeptHandler {
	return &DeptHandler{service: service}
}

// DeptTree handles GET /admin/api/org/dept/tree.
func (h *DeptHandler) DeptTree(c *router.Context) {
	res, err := h.service.Tree(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// DeptCreate handles POST /admin/api/org/dept/create.
func (h *DeptHandler) DeptCreate(c *router.Context) {
	var in adminreq.DeptSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), deptSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// DeptUpdate handles POST /admin/api/org/dept/update.
func (h *DeptHandler) DeptUpdate(c *router.Context) {
	var in adminreq.DeptSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), deptSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// DeptDelete handles POST /admin/api/org/dept/delete.
func (h *DeptHandler) DeptDelete(c *router.Context) {
	var in adminreq.DeptDeleteRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Identity(), in.ID.Uint64()); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func deptSaveInput(in adminreq.DeptSaveRequest) deptsvc.SaveInput {
	return deptsvc.SaveInput{
		ID:       in.ID.Uint64(),
		ParentID: in.ParentID.Uint64(),
		Name:     in.Name,
		LeaderID: in.LeaderID.Uint64(),
		Sort:     in.Sort,
		Status:   in.Status,
	}
}
