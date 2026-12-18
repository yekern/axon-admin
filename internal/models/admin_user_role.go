package models

// AdminUserRole 是用户-角色关联（联合主键，无独立 ID/时间戳）。
type AdminUserRole struct {
	UserId uint64 `gorm:"column:user_id;primaryKey" json:"user_id"`
	RoleId uint64 `gorm:"column:role_id;primaryKey" json:"role_id"`
}
