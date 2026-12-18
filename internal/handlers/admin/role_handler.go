package admin

import (
	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	rolesvc "axon-admin/internal/services/role"
	"axon-admin/internal/shared"
)

// RoleHandler 处理角色管理与角色权限分配接口。
type RoleHandler struct {
	service *rolesvc.Service
}

// NewRoleHandler constructs RoleHandler.
func NewRoleHandler(service *rolesvc.Service) *RoleHandler {
	return &RoleHandler{service: service}
}

// RoleList handles GET /admin/api/role/list.
func (h *RoleHandler) RoleList(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity(), rolesvc.ListQuery{
		Query: database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Name:  c.Query("name"),
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// RoleAll handles GET /admin/api/role/all.
func (h *RoleHandler) RoleAll(c *router.Context) {
	res, err := h.service.All(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RoleCreate handles POST /admin/api/role/create.
func (h *RoleHandler) RoleCreate(c *router.Context) {
	var in adminreq.RoleSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), roleSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RoleUpdate handles POST /admin/api/role/update.
func (h *RoleHandler) RoleUpdate(c *router.Context) {
	var in adminreq.RoleSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), roleSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RoleDelete handles POST /admin/api/role/delete?id=.
func (h *RoleHandler) RoleDelete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// RoleAssignPermissions handles POST /admin/api/role/assign-permissions.
func (h *RoleHandler) RoleAssignPermissions(c *router.Context) {
	var in adminreq.RoleAssignRequest
	if !in.Bind(c) {
		return
	}
	roleID := in.RoleID.Uint64()
	if roleID == 0 {
		c.Fail(shared.BadRequest("缺少角色 ID"))
		return
	}
	if err := h.service.AssignPermissions(c.Request.Context(), c.Identity(), roleID, []uint64(in.PermissionIDs)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// RoleMenusID handles GET /admin/api/role/getMenusID?role_id=.
func (h *RoleHandler) RoleMenusID(c *router.Context) {
	res, err := h.service.MenuIDs(c.Request.Context(), c.Identity(), c.Query("role_id"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RoleDeptIDs handles GET /admin/api/role/getDeptIDs?role_id=.
func (h *RoleHandler) RoleDeptIDs(c *router.Context) {
	res, err := h.service.DeptIDs(c.Request.Context(), c.Identity(), c.Query("role_id"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

func roleSaveInput(in adminreq.RoleSaveRequest) rolesvc.SaveInput {
	return rolesvc.SaveInput{
		ID:        in.ID.Uint64(),
		Name:      in.Name,
		Key:       in.Key,
		Remark:    in.Remark,
		Status:    in.Status,
		DataScope: in.DataScope,
		DeptIDs:   []uint64(in.DeptIDs),
	}
}
