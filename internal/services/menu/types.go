// Package menu 实现管理后台端的动态菜单与菜单管理业务逻辑。
package menu

// MenuItem 是菜单管理接口返回的节点（ID 字符串化）。
type MenuItem struct {
	ID         string            `json:"id"`
	Pid        string            `json:"pid"`
	Name       string            `json:"name"`
	Title      string            `json:"title"`
	TitleI18n  map[string]string `json:"title_i18n"`
	Type       int               `json:"type"`
	Icon       string            `json:"icon"`
	Path       string            `json:"path"`
	Component  string            `json:"component"`
	Permission string            `json:"permission"`
	Sort       int               `json:"sort"`
	IsVisible  string            `json:"is_visible"`
	Status     string            `json:"status"`
	Children   []*MenuItem       `json:"children,omitempty"`
}

// RouteMeta / RouteNode 对应前端 addAsyncRoutes 消费的动态路由结构。
type RouteMeta struct {
	Title     string            `json:"title"`
	TitleI18n map[string]string `json:"titleI18n,omitempty"`
	Icon      string            `json:"icon,omitempty"`
	Rank      int               `json:"rank"`
	ShowLink  bool              `json:"showLink"`
}

// RouteNode 是一个动态路由节点（目录无 component，叶子为页面）。
type RouteNode struct {
	Path      string       `json:"path"`
	Name      string       `json:"name"`
	Component string       `json:"component,omitempty"`
	Meta      RouteMeta    `json:"meta"`
	Children  []*RouteNode `json:"children,omitempty"`

	dir bool
}

// SaveInput 是菜单新增/编辑的业务入参（与 HTTP DTO 解耦）。
type SaveInput struct {
	ID         uint64
	Pid        uint64
	Name       string
	Title      string
	TitleI18n  map[string]string
	Type       int
	Icon       string
	Path       string
	Component  string
	Permission string
	Sort       int
	IsVisible  string
	Status     string
}

// Service 负责动态菜单与菜单管理 CRUD。
