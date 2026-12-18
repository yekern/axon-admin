// Package role 实现管理后台端的角色与角色权限分配业务逻辑。
package role

import "github.com/yekern/axon/database"

// ListQuery 是角色分页查询条件。
type ListQuery struct {
	database.Query
	Name string
}

// Item 是角色列表项（key 对应数据库 code 字段）。
type Item struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	Status    string `json:"status"`
	Remark    string `json:"remark"`
	DataScope string `json:"data_scope"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// Option 是角色下拉选项。
type Option struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Key    string `json:"key"`
	Status string `json:"status"`
}

// SaveInput 是角色新增/编辑的业务入参。
type SaveInput struct {
	ID        uint64
	Name      string
	Key       string
	Remark    string
	Status    string
	DataScope string
	DeptIDs   []uint64
}

// Service 负责角色 CRUD 与权限分配。
