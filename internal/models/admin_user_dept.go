package models

// AdminUserDept 是用户任职部门关联（联合主键；sort 记录顺序，首项为主部门）。
type AdminUserDept struct {
	UserId uint64 `gorm:"column:user_id;primaryKey" json:"user_id"`
	DeptId uint64 `gorm:"column:dept_id;primaryKey" json:"dept_id"`
	Sort   int    `gorm:"column:sort;not null;default:0" json:"sort"`
}

// TableName pins the singular table name used by migrations.
func (AdminUserDept) TableName() string { return "admin_user_dept" }
