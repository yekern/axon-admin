package models

// AdminUserPost 是用户任职岗位关联（联合主键）。
type AdminUserPost struct {
	UserId uint64 `gorm:"column:user_id;primaryKey" json:"user_id"`
	PostId uint64 `gorm:"column:post_id;primaryKey" json:"post_id"`
}

// TableName pins the singular table name used by migrations.
func (AdminUserPost) TableName() string { return "admin_user_post" }
