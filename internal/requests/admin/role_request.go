package admin

import "github.com/yekern/axon/router"

// RoleSaveRequest 是 role/create 与 role/update 共用的请求 DTO。
type RoleSaveRequest struct {
	ID        FlexID     `json:"id"`
	Name      string     `json:"name" validate:"required,max=64"`
	Key       string     `json:"key" validate:"required,max=64"`
	Remark    string     `json:"remark" validate:"omitempty,max=255"`
	Status    string     `json:"status" validate:"omitempty,oneof=Y N"`
	DataScope string     `json:"data_scope" validate:"omitempty,oneof=all dept_children dept self custom"`
	DeptIDs   FlexIDList `json:"dept_ids"`
}

// Bind binds the current request into r and validates it.
func (r *RoleSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// RoleAssignRequest 是 role/assign-permissions 的请求 DTO。
type RoleAssignRequest struct {
	RoleID        FlexID     `json:"role_id" validate:"required"`
	RoleName      string     `json:"role_name"`
	PermissionIDs FlexIDList `json:"permission_ids"`
}

// Bind binds the current request into r and validates it.
func (r *RoleAssignRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
