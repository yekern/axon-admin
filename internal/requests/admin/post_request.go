package admin

import "github.com/yekern/axon/router"

// PostSaveRequest 是 org/post/create 与 org/post/update 共用的请求 DTO。
type PostSaveRequest struct {
	ID     FlexID `json:"id"`
	Code   string `json:"code" validate:"required,max=64"`
	Name   string `json:"name" validate:"required,max=64"`
	Sort   int    `json:"sort" validate:"gte=0,lte=9999"`
	Status string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark string `json:"remark" validate:"omitempty,max=255"`
}

// Bind binds the current request into r and validates it.
func (r *PostSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// PostDeleteRequest 是 org/post/delete 的请求 DTO（前端以 JSON body 传 id）。
type PostDeleteRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds the current request into r and validates it.
func (r *PostDeleteRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
