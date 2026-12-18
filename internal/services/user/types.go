// Package user 实现管理后台端的用户管理、会话踢下线与临时按钮权限业务逻辑。
package user

import "github.com/yekern/axon/database"

// ListQuery 是用户分页查询条件。
type ListQuery struct {
	database.Query
	Keyword         string
	Status          string
	DeptID          uint64
	IncludeChildren bool
	NoDept          bool
}

// Item 是用户列表项。
type Item struct {
	ID        string   `json:"id"`
	Username  string   `json:"username"`
	Nickname  string   `json:"nickname"`
	Avatar    string   `json:"avatar"`
	Email     string   `json:"email"`
	Mobile    string   `json:"mobile"`
	Status    string   `json:"status"`
	ExpiresAt int64    `json:"expires_at"`
	Online    bool     `json:"online"`
	Roles     []string `json:"roles"`
	RolesID   []string `json:"roles_id"`
	DeptID    string   `json:"dept_id"`
	DeptIDs   []string `json:"dept_ids"`
	DeptNames []string `json:"dept_names"`
	PostIDs   []string `json:"post_ids"`
	PostNames []string `json:"post_names"`
	CreatedAt int64    `json:"created_at"`
	LastLogin int64    `json:"last_login_at"`
}

// SaveInput 是用户新增/编辑的业务入参。
type SaveInput struct {
	ID        uint64
	Username  string
	Password  string
	Nickname  string
	Email     string
	Mobile    string
	Status    string
	DeptID    uint64
	DeptIDs   []uint64
	PostIDs   []uint64
	RoleIDs   []uint64
	ExpiresAt int64
}

// ExtraPermissionItem 是用户当前有效临时权限条目。
type ExtraPermissionItem struct {
	MenuID        string `json:"menu_id"`
	Title         string `json:"title"`
	Permission    string `json:"permission"`
	PageTitle     string `json:"page_title"`
	ExpiresAt     int64  `json:"expires_at"`
	Reason        string `json:"reason"`
	CreatedBy     string `json:"created_by"`
	CreatedByName string `json:"created_by_name"`
}

// ExtraPermissionView 是用户角色菜单 ID 与临时授权视图。
type ExtraPermissionView struct {
	RoleMenuIDs []string              `json:"role_menu_ids"`
	Extra       []ExtraPermissionItem `json:"extra"`
}

// ExtraGrantInput 是追加/续期临时权限的业务入参。
type ExtraGrantInput struct {
	UserID    uint64
	MenuIDs   []uint64
	ExpiresAt int64
	Reason    string
}
