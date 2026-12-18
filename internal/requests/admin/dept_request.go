package admin

import "github.com/yekern/axon/router"

// DeptSaveRequest 是 org/dept/create 与 org/dept/update 共用的请求 DTO。
type DeptSaveRequest struct {
	ID       FlexID `json:"id"`
	ParentID FlexID `json:"parent_id"`
	Name     string `json:"name" validate:"required,max=64"`
	LeaderID FlexID `json:"leader_id"`
	Sort     int    `json:"sort" validate:"gte=0,lte=9999"`
	Status   string `json:"status" validate:"omitempty,oneof=Y N"`
}

// Bind binds the current request into r and validates it.
func (r *DeptSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// DeptDeleteRequest 是 org/dept/delete 的请求 DTO（前端以 JSON body 传 id）。
type DeptDeleteRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds the current request into r and validates it.
func (r *DeptDeleteRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
