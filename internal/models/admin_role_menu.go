package models

// AdminRoleMenu 是角色-菜单/按钮授权关联（联合主键，无独立 ID/时间戳）。
type AdminRoleMenu struct {
	RoleId uint64 `gorm:"column:role_id;primaryKey" json:"role_id"`
	MenuId uint64 `gorm:"column:menu_id;primaryKey" json:"menu_id"`
}
