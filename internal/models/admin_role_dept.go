package models

// AdminRoleDept 是角色自定义数据范围授权部门关联（联合主键）。
type AdminRoleDept struct {
	RoleId uint64 `gorm:"column:role_id;primaryKey" json:"role_id"`
	DeptId uint64 `gorm:"column:dept_id;primaryKey" json:"dept_id"`
}

// TableName pins the singular table name used by migrations.
func (AdminRoleDept) TableName() string { return "admin_role_dept" }
