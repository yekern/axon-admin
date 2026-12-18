package admin

import "github.com/yekern/axon/router"

// UserSaveRequest 是 user/create 与 user/update 共用的请求 DTO。
type UserSaveRequest struct {
	ID        FlexID     `json:"id"`
	Username  string     `json:"username" validate:"required,max=64"`
	Password  string     `json:"password"`
	Nickname  string     `json:"nickname" validate:"omitempty,max=64"`
	Email     string     `json:"email" validate:"omitempty,email,max=128"`
	Mobile    string     `json:"mobile" validate:"omitempty,max=32"`
	Status    string     `json:"status" validate:"omitempty,oneof=Y N"`
	DeptID    FlexID     `json:"dept_id"`
	DeptIDs   FlexIDList `json:"dept_ids"`
	PostIDs   FlexIDList `json:"post_ids"`
	RolesID   FlexIDList `json:"roles_id"`
	ExpiresAt int64      `json:"expires_at" validate:"gte=0"`
}

// Bind binds the current request into r and validates it.
func (r *UserSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ExtraGrantRequest 是 user/extra-permissions/grant 的请求 DTO。
type ExtraGrantRequest struct {
	UserID    FlexID     `json:"user_id" validate:"required"`
	MenuIDs   FlexIDList `json:"menu_ids" validate:"required,min=1"`
	ExpiresAt int64      `json:"expires_at" validate:"gte=0"`
	Reason    string     `json:"reason" validate:"required,max=255"`
}

// Bind binds the current request into r and validates it.
func (r *ExtraGrantRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ExtraRevokeRequest 是 user/extra-permissions/revoke 的请求 DTO。
type ExtraRevokeRequest struct {
	UserID  FlexID     `json:"user_id" validate:"required"`
	MenuIDs FlexIDList `json:"menu_ids" validate:"required,min=1"`
}

// Bind binds the current request into r and validates it.
func (r *ExtraRevokeRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
