package models

// 管理后台基础字典值，与 database/migrations/00001_create_admin_tables.sql 的默认值一致。
const (
	AdminStatusEnabled  = "Y"
	AdminStatusDisabled = "N"

	AdminMenuTypeDir    = 0
	AdminMenuTypeMenu   = 1
	AdminMenuTypeButton = 2

	// AdminSuperRoleCode 授予通配权限的管理员角色编码。
	AdminSuperRoleCode = "admin"
	// AdminBuiltinUsername 是内置超级管理员账号用户名(不可改名/停用/删除)。
	AdminBuiltinUsername = "admin"
	// AdminSuperPermission 是前端按钮权限组件的超管通配符。
	AdminSuperPermission = "*:*:*"

	// AdminDataScope* 对应角色数据范围（S3 仅存储/回显，数据过滤由后续域接入）。
	AdminDataScopeAll          = "all"
	AdminDataScopeDeptChildren = "dept_children"
	AdminDataScopeDept         = "dept"
	AdminDataScopeSelf         = "self"
	AdminDataScopeCustom       = "custom"
)
