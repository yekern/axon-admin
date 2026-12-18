package seeders

import (
	"context"
	"errors"
	"os"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/crypt"
	"github.com/yekern/axon/seed"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
)

const defaultAdminPassword = "admin123456"

// AdminSeeder 创建初始超级管理员、角色与种子菜单（幂等）。
type AdminSeeder struct {
	app *axon.Application
}

// NewAdminSeeder constructs AdminSeeder with the Application-scoped DB.
func NewAdminSeeder(app *axon.Application) *AdminSeeder {
	return &AdminSeeder{app: app}
}

// Run implements seed.Seeder.
func (s *AdminSeeder) Run(ctx context.Context) error {
	if s.app == nil || s.app.DB() == nil {
		return errors.New("admin seeder: DB not injected")
	}
	users := repositories.NewAdminUserRepository(s.app)
	roles := repositories.NewAdminRoleRepository(s.app)
	menus := repositories.NewAdminMenuRepository(s.app)
	userRoles := repositories.NewAdminUserRoleRepository(s.app)
	roleMenus := repositories.NewAdminRoleMenuRepository(s.app)
	storageChannels := repositories.NewSysStorageChannelRepository(s.app)
	var channelCount int64
	if err := storageChannels.DB().WithContext(ctx).Model(&models.SysStorageChannel{}).Count(&channelCount).Error; err != nil {
		return err
	}
	if channelCount == 0 {
		if err := storageChannels.Create(ctx, &models.SysStorageChannel{
			Name:      "本地存储",
			Driver:    models.StorageDriverLocal,
			IsDefault: "Y",
			Status:    models.AdminStatusEnabled,
			Remark:    "系统默认本地存储渠道",
		}); err != nil {
			return err
		}
	}

	role, err := ensureAdminRole(ctx, roles, models.AdminRole{
		Name:   "超级管理员",
		Code:   models.AdminSuperRoleCode,
		Status: models.AdminStatusEnabled,
		Remark: "内置超级管理员角色",
	})
	if err != nil {
		return err
	}
	user, err := ensureAdminUser(ctx, users)
	if err != nil {
		return err
	}
	if err := ensureAdminUserRole(ctx, userRoles, user.ID, role.ID); err != nil {
		return err
	}

	dir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid:       0,
		Name:      "System",
		Title:     "系统管理",
		TitleI18n: `{"en":"System","ko":"시스템"}`,
		Type:      models.AdminMenuTypeDir,
		Icon:      "ep:setting",
		Path:      "/system",
		Sort:      2,
		IsVisible: models.AdminStatusEnabled,
		Status:    models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	auditDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Audit", Title: "审计日志", TitleI18n: `{"en":"Audit","ko":"감사 로그"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:document", Path: "/audit", Sort: 3,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	monitorDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Monitor", Title: "系统监控", TitleI18n: `{"en":"Monitoring","ko":"시스템 모니터링"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:data-line", Path: "/monitor", Sort: 4,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	cronDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Cron", Title: "定时任务", TitleI18n: `{"en":"Scheduled Tasks","ko":"예약 작업"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:timer", Path: "/cron", Sort: 5,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	emailDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Email", Title: "邮件管理", TitleI18n: `{"en":"Email","ko":"이메일 관리"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:message", Path: "/email", Sort: 6,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	smsDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Sms", Title: "短信管理", TitleI18n: `{"en":"SMS","ko":"문자 관리"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:chat-dot-square", Path: "/sms", Sort: 7,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	payDir, err := ensureAdminMenu(ctx, menus, models.AdminMenu{
		Pid: 0, Name: "Pay", Title: "支付管理", TitleI18n: `{"en":"Payments","ko":"결제 관리"}`,
		Type: models.AdminMenuTypeDir, Icon: "ep:wallet", Path: "/pay", Sort: 8,
		IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled,
	})
	if err != nil {
		return err
	}
	allMenus := []*models.AdminMenu{dir, auditDir, monitorDir, cronDir, emailDir, smsDir, payDir}
	groups := []struct {
		parent  string
		menu    models.AdminMenu
		buttons []models.AdminMenu
	}{
		{
			menu: models.AdminMenu{
				Name: "PermissionMenu", Title: "菜单管理", TitleI18n: `{"en":"Menu Management","ko":"메뉴 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:menu", Path: "/system/menu",
				Component: "permission/menu/index", Permission: "permission:menu:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionMenuAdd", Title: "新增菜单", TitleI18n: `{"en":"Add Menu","ko":"메뉴 추가"}`, Type: models.AdminMenuTypeButton, Permission: "permission:menu:add", Sort: 1},
				{Name: "PermissionMenuEdit", Title: "编辑菜单", TitleI18n: `{"en":"Edit Menu","ko":"메뉴 수정"}`, Type: models.AdminMenuTypeButton, Permission: "permission:menu:edit", Sort: 2},
				{Name: "PermissionMenuDel", Title: "删除菜单", TitleI18n: `{"en":"Delete Menu","ko":"메뉴 삭제"}`, Type: models.AdminMenuTypeButton, Permission: "permission:menu:del", Sort: 3},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "OrgPage", Title: "组织架构", TitleI18n: `{"en":"Organization","ko":"조직 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:office-building", Path: "/system/org",
				Component: "permission/org/index", Permission: "permission:user:list", Sort: 2,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionUserAdd", Title: "新增用户", Type: models.AdminMenuTypeButton, Permission: "permission:user:add", Sort: 1},
				{Name: "PermissionUserEdit", Title: "编辑用户", Type: models.AdminMenuTypeButton, Permission: "permission:user:edit", Sort: 2},
				{Name: "PermissionUserDelete", Title: "删除用户", Type: models.AdminMenuTypeButton, Permission: "permission:user:delete", Sort: 3},
				{Name: "PermissionUserKick", Title: "强制下线", Type: models.AdminMenuTypeButton, Permission: "permission:user:kick", Sort: 4},
				{Name: "PermissionUserReset2fa", Title: "重置两步验证", Type: models.AdminMenuTypeButton, Permission: "permission:user:reset2fa", Sort: 5},
				{Name: "PermissionUserAssign", Title: "临时权限", Type: models.AdminMenuTypeButton, Permission: "permission:user:assignPermission", Sort: 6},
				{Name: "PermissionUserExport", Title: "导出用户", Type: models.AdminMenuTypeButton, Permission: "permission:user:export", Sort: 7},
				{Name: "PermissionDeptCreate", Title: "新增部门", Type: models.AdminMenuTypeButton, Permission: "permission:dept:create", Sort: 8},
				{Name: "PermissionDeptUpdate", Title: "编辑部门", Type: models.AdminMenuTypeButton, Permission: "permission:dept:update", Sort: 9},
				{Name: "PermissionDeptDelete", Title: "删除部门", Type: models.AdminMenuTypeButton, Permission: "permission:dept:delete", Sort: 10},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "RolePage", Title: "角色管理", TitleI18n: `{"en":"Role Management","ko":"역할 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:user-filled", Path: "/system/role",
				Component: "permission/role/index", Permission: "permission:role:list", Sort: 3,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionRoleAdd", Title: "新增角色", Type: models.AdminMenuTypeButton, Permission: "permission:role:add", Sort: 1},
				{Name: "PermissionRoleEdit", Title: "编辑角色", Type: models.AdminMenuTypeButton, Permission: "permission:role:edit", Sort: 2},
				{Name: "PermissionRoleDelete", Title: "删除角色", Type: models.AdminMenuTypeButton, Permission: "permission:role:delete", Sort: 3},
				{Name: "PermissionRoleAssign", Title: "分配权限", Type: models.AdminMenuTypeButton, Permission: "permission:role:assignPermission", Sort: 4},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "PostPage", Title: "岗位管理", TitleI18n: `{"en":"Post Management","ko":"직위 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:suitcase", Path: "/system/post",
				Component: "permission/post/index", Permission: "permission:post:list", Sort: 4,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionPostCreate", Title: "新增岗位", Type: models.AdminMenuTypeButton, Permission: "permission:post:create", Sort: 1},
				{Name: "PermissionPostUpdate", Title: "编辑岗位", Type: models.AdminMenuTypeButton, Permission: "permission:post:update", Sort: 2},
				{Name: "PermissionPostDelete", Title: "删除岗位", Type: models.AdminMenuTypeButton, Permission: "permission:post:delete", Sort: 3},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "DictPage", Title: "数据字典", TitleI18n: `{"en":"Dictionary","ko":"데이터 사전"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:collection", Path: "/system/dict",
				Component: "system/dict/index", Permission: "dict:type:list", Sort: 5,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionDictTypeAdd", Title: "新增字典类型", Type: models.AdminMenuTypeButton, Permission: "dict:type:add", Sort: 1},
				{Name: "PermissionDictTypeEdit", Title: "编辑字典类型", Type: models.AdminMenuTypeButton, Permission: "dict:type:edit", Sort: 2},
				{Name: "PermissionDictTypeDelete", Title: "删除字典类型", Type: models.AdminMenuTypeButton, Permission: "dict:type:delete", Sort: 3},
				{Name: "PermissionDictItemAdd", Title: "新增字典项", Type: models.AdminMenuTypeButton, Permission: "dict:item:add", Sort: 4},
				{Name: "PermissionDictItemEdit", Title: "编辑字典项", Type: models.AdminMenuTypeButton, Permission: "dict:item:edit", Sort: 5},
				{Name: "PermissionDictItemDelete", Title: "删除字典项", Type: models.AdminMenuTypeButton, Permission: "dict:item:delete", Sort: 6},
				{Name: "PermissionDictItemImport", Title: "导入字典项", Type: models.AdminMenuTypeButton, Permission: "dict:item:import", Sort: 7},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "SiteSettingsPage", Title: "站点设置", TitleI18n: `{"en":"Site Settings","ko":"사이트 설정"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:brush", Path: "/system/site-settings",
				Component: "system/site-settings/index", Permission: "site:settings:list", Sort: 6,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionBrandSave", Title: "保存站点品牌", Type: models.AdminMenuTypeButton, Permission: "brand:save", Sort: 1},
				{Name: "PermissionSiteSecuritySave", Title: "保存安全设置", Type: models.AdminMenuTypeButton, Permission: "site:security:save", Sort: 2},
				{Name: "PermissionSiteStorageSave", Title: "保存存储设置", Type: models.AdminMenuTypeButton, Permission: "site:storage:save", Sort: 3},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "ClientConfigPage", Title: "客户端配置", TitleI18n: `{"en":"Client Config","ko":"클라이언트 설정"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:connection", Path: "/system/client-config",
				Component: "system/client-config/index", Permission: "clientconfig:list", Sort: 7,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionClientConfigAdd", Title: "新增客户端配置", Type: models.AdminMenuTypeButton, Permission: "clientconfig:add", Sort: 1},
				{Name: "PermissionClientConfigEdit", Title: "编辑客户端配置", Type: models.AdminMenuTypeButton, Permission: "clientconfig:edit", Sort: 2},
				{Name: "PermissionClientConfigRemove", Title: "移除下发", Type: models.AdminMenuTypeButton, Permission: "clientconfig:remove", Sort: 3},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "AttachmentPage", Title: "附件管理", TitleI18n: `{"en":"Attachments","ko":"첨부 파일"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:folder", Path: "/system/attachment",
				Component: "attachment/index", Permission: "attachment:list", Sort: 8,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionAttachmentExport", Title: "导出附件", Type: models.AdminMenuTypeButton, Permission: "attachment:export", Sort: 1},
				{Name: "PermissionAttachmentDelete", Title: "删除附件", Type: models.AdminMenuTypeButton, Permission: "attachment:attachment:delete", Sort: 2},
				{Name: "PermissionAttachmentRestore", Title: "恢复附件", Type: models.AdminMenuTypeButton, Permission: "attachment:restore", Sort: 3},
				{Name: "PermissionAttachmentPurge", Title: "彻底删除附件", Type: models.AdminMenuTypeButton, Permission: "attachment:purge", Sort: 4},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "StorageChannelPage", Title: "存储渠道", TitleI18n: `{"en":"Storage Channels","ko":"스토리지 채널"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:coin", Path: "/system/storage-channel",
				Component: "storage/channel/index", Permission: "storage:channel:list", Sort: 9,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionStorageChannelAdd", Title: "新增渠道", Type: models.AdminMenuTypeButton, Permission: "storage:channel:add", Sort: 1},
				{Name: "PermissionStorageChannelEdit", Title: "编辑渠道", Type: models.AdminMenuTypeButton, Permission: "storage:channel:edit", Sort: 2},
				{Name: "PermissionStorageChannelDelete", Title: "删除渠道", Type: models.AdminMenuTypeButton, Permission: "storage:channel:delete", Sort: 3},
				{Name: "PermissionStorageChannelDefault", Title: "设为默认", Type: models.AdminMenuTypeButton, Permission: "storage:channel:setDefault", Sort: 4},
			},
		},
		{
			menu: models.AdminMenu{
				Name: "NotifyPage", Title: "通知中心", TitleI18n: `{"en":"Notifications","ko":"알림 센터"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:bell", Path: "/system/notify",
				Component: "system/notify/index", Permission: "notify:view", Sort: 10,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionNotifyCreate", Title: "发布通知", Type: models.AdminMenuTypeButton, Permission: "notify:create", Sort: 1},
				{Name: "PermissionNotifyAlertSave", Title: "保存告警设置", Type: models.AdminMenuTypeButton, Permission: "notify:alert:save", Sort: 2},
			},
		},
		{
			parent: "audit",
			menu: models.AdminMenu{
				Name: "AuditLogPage", Title: "操作日志", TitleI18n: `{"en":"Operation Logs","ko":"작업 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:tickets", Path: "/audit/log",
				Component: "audit/log/index", Permission: "audit:log:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionAuditLogExport", Title: "导出操作日志", Type: models.AdminMenuTypeButton, Permission: "audit:log:export", Sort: 1},
			},
		},
		{
			parent: "audit",
			menu: models.AdminMenu{
				Name: "LoginLogPage", Title: "登录日志", TitleI18n: `{"en":"Login Logs","ko":"로그인 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:key", Path: "/audit/login",
				Component: "audit/login/index", Permission: "audit:login:list", Sort: 2,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionAuditLoginExport", Title: "导出登录日志", Type: models.AdminMenuTypeButton, Permission: "audit:login:export", Sort: 1},
			},
		},
		{
			parent: "monitor",
			menu: models.AdminMenu{
				Name: "MonitorInfoPage", Title: "运行信息", TitleI18n: `{"en":"Runtime Info","ko":"운영 정보"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:monitor", Path: "/monitor/info",
				Component: "monitor/info/index", Permission: "monitor:info:list", Sort: 1,
			},
		},
		{
			parent: "monitor",
			menu: models.AdminMenu{
				Name: "MonitorCachePage", Title: "缓存管理", TitleI18n: `{"en":"Cache","ko":"캐시 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:coin", Path: "/monitor/cache",
				Component: "monitor/cache/index", Permission: "monitor:cache:list", Sort: 2,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionMonitorCacheDelete", Title: "删除缓存键", Type: models.AdminMenuTypeButton, Permission: "monitor:cache:delete", Sort: 1},
			},
		},
		{
			parent: "monitor",
			menu: models.AdminMenu{
				Name: "MonitorLogPage", Title: "系统日志", TitleI18n: `{"en":"System Logs","ko":"시스템 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:document", Path: "/monitor/log",
				Component: "monitor/log/index", Permission: "monitor:log:list", Sort: 3,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionMonitorLogView", Title: "查看/下载日志", Type: models.AdminMenuTypeButton, Permission: "monitor:log:view", Sort: 1},
			},
		},
		{
			parent: "cron",
			menu: models.AdminMenu{
				Name: "CronTaskPage", Title: "任务管理", TitleI18n: `{"en":"Task Management","ko":"작업 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:alarm-clock", Path: "/cron/task",
				Component: "cron/task/index", Permission: "cron:task:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionCronTaskAdd", Title: "新增任务", Type: models.AdminMenuTypeButton, Permission: "cron:task:add", Sort: 1},
				{Name: "PermissionCronTaskEdit", Title: "编辑任务", Type: models.AdminMenuTypeButton, Permission: "cron:task:edit", Sort: 2},
				{Name: "PermissionCronTaskDelete", Title: "删除任务", Type: models.AdminMenuTypeButton, Permission: "cron:task:delete", Sort: 3},
				{Name: "PermissionCronTaskToggle", Title: "启停任务", Type: models.AdminMenuTypeButton, Permission: "cron:task:toggle", Sort: 4},
				{Name: "PermissionCronTaskRun", Title: "执行一次", Type: models.AdminMenuTypeButton, Permission: "cron:task:run", Sort: 5},
			},
		},
		{
			parent: "cron",
			menu: models.AdminMenu{
				Name: "CronLogPage", Title: "执行日志", TitleI18n: `{"en":"Execution Logs","ko":"실행 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:list", Path: "/cron/log",
				Component: "cron/log/index", Permission: "cron:log:list", Sort: 2,
			},
		},
		{
			parent: "email",
			menu: models.AdminMenu{
				Name: "EmailChannelPage", Title: "邮件渠道", TitleI18n: `{"en":"Email Channels","ko":"이메일 채널"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:promotion", Path: "/email/channel",
				Component: "email/channel/index", Permission: "email:channel:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionEmailChannelAdd", Title: "新增邮件渠道", Type: models.AdminMenuTypeButton, Permission: "email:channel:add", Sort: 1},
				{Name: "PermissionEmailChannelEdit", Title: "编辑邮件渠道", Type: models.AdminMenuTypeButton, Permission: "email:channel:edit", Sort: 2},
				{Name: "PermissionEmailChannelDelete", Title: "删除邮件渠道", Type: models.AdminMenuTypeButton, Permission: "email:channel:delete", Sort: 3},
				{Name: "PermissionEmailChannelDefault", Title: "设为默认邮件渠道", Type: models.AdminMenuTypeButton, Permission: "email:channel:setDefault", Sort: 4},
			},
		},
		{
			parent: "email",
			menu: models.AdminMenu{
				Name: "EmailTemplatePage", Title: "邮件模版", TitleI18n: `{"en":"Email Templates","ko":"이메일 템플릿"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:document-copy", Path: "/email/template",
				Component: "email/template/index", Permission: "email:template:list", Sort: 2,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionEmailTemplateAdd", Title: "新增邮件模版", Type: models.AdminMenuTypeButton, Permission: "email:template:add", Sort: 1},
				{Name: "PermissionEmailTemplateEdit", Title: "编辑邮件模版", Type: models.AdminMenuTypeButton, Permission: "email:template:edit", Sort: 2},
				{Name: "PermissionEmailTemplateDelete", Title: "删除邮件模版", Type: models.AdminMenuTypeButton, Permission: "email:template:delete", Sort: 3},
				{Name: "PermissionEmailTemplateTestSend", Title: "测试发送邮件", Type: models.AdminMenuTypeButton, Permission: "email:template:testSend", Sort: 4},
			},
		},
		{
			parent: "email",
			menu: models.AdminMenu{
				Name: "EmailLogPage", Title: "邮件发送日志", TitleI18n: `{"en":"Email Logs","ko":"이메일 발송 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:postcard", Path: "/email/log",
				Component: "email/log/index", Permission: "email:log:list", Sort: 3,
			},
		},
		{
			parent: "sms",
			menu: models.AdminMenu{
				Name: "SmsChannelPage", Title: "短信渠道", TitleI18n: `{"en":"SMS Channels","ko":"문자 채널"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:cellphone", Path: "/sms/channel",
				Component: "sms/channel/index", Permission: "sms:channel:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionSmsChannelAdd", Title: "新增短信渠道", Type: models.AdminMenuTypeButton, Permission: "sms:channel:add", Sort: 1},
				{Name: "PermissionSmsChannelEdit", Title: "编辑短信渠道", Type: models.AdminMenuTypeButton, Permission: "sms:channel:edit", Sort: 2},
				{Name: "PermissionSmsChannelDelete", Title: "删除短信渠道", Type: models.AdminMenuTypeButton, Permission: "sms:channel:delete", Sort: 3},
				{Name: "PermissionSmsChannelDefault", Title: "设为默认短信渠道", Type: models.AdminMenuTypeButton, Permission: "sms:channel:setDefault", Sort: 4},
			},
		},
		{
			parent: "sms",
			menu: models.AdminMenu{
				Name: "SmsTemplatePage", Title: "短信模版", TitleI18n: `{"en":"SMS Templates","ko":"문자 템플릿"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:chat-dot-round", Path: "/sms/template",
				Component: "sms/template/index", Permission: "sms:template:list", Sort: 2,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionSmsTemplateAdd", Title: "新增短信模版", Type: models.AdminMenuTypeButton, Permission: "sms:template:add", Sort: 1},
				{Name: "PermissionSmsTemplateEdit", Title: "编辑短信模版", Type: models.AdminMenuTypeButton, Permission: "sms:template:edit", Sort: 2},
				{Name: "PermissionSmsTemplateDelete", Title: "删除短信模版", Type: models.AdminMenuTypeButton, Permission: "sms:template:delete", Sort: 3},
				{Name: "PermissionSmsTemplateTestSend", Title: "测试发送短信", Type: models.AdminMenuTypeButton, Permission: "sms:template:testSend", Sort: 4},
			},
		},
		{
			parent: "sms",
			menu: models.AdminMenu{
				Name: "SmsLogPage", Title: "短信发送日志", TitleI18n: `{"en":"SMS Logs","ko":"문자 발송 로그"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:postcard", Path: "/sms/log",
				Component: "sms/log/index", Permission: "sms:log:list", Sort: 3,
			},
		},
		{
			menu: models.AdminMenu{
				Name: "OAuthPage", Title: "三方登录", TitleI18n: `{"en":"OAuth","ko":"소셜 로그인"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:connection", Path: "/system/oauth",
				Component: "system/oauth/index", Permission: "oauth:channel:list", Sort: 11,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionOAuthCreate", Title: "新增三方登录渠道", Type: models.AdminMenuTypeButton, Permission: "oauth:channel:create", Sort: 1},
				{Name: "PermissionOAuthUpdate", Title: "编辑/自检三方登录渠道", Type: models.AdminMenuTypeButton, Permission: "oauth:channel:update", Sort: 2},
				{Name: "PermissionOAuthDelete", Title: "删除三方登录渠道", Type: models.AdminMenuTypeButton, Permission: "oauth:channel:delete", Sort: 3},
			},
		},
		{
			parent: "pay",
			menu: models.AdminMenu{
				Name: "PayChannelPage", Title: "渠道管理", TitleI18n: `{"en":"Channels","ko":"채널 관리"}`,
				Type: models.AdminMenuTypeMenu, Icon: "ep:credit-card", Path: "/pay/channel",
				Component: "pay/channel/index", Permission: "pay:channel:list", Sort: 1,
			},
			buttons: []models.AdminMenu{
				{Name: "PermissionPayChannelAdd", Title: "新增支付渠道", Type: models.AdminMenuTypeButton, Permission: "pay:channel:add", Sort: 1},
				{Name: "PermissionPayChannelEdit", Title: "编辑/自检支付渠道", Type: models.AdminMenuTypeButton, Permission: "pay:channel:edit", Sort: 2},
				{Name: "PermissionPayChannelDelete", Title: "删除支付渠道", Type: models.AdminMenuTypeButton, Permission: "pay:channel:delete", Sort: 3},
			},
		},
	}
	for _, group := range groups {
		parentID := dir.ID
		switch group.parent {
		case "audit":
			parentID = auditDir.ID
		case "monitor":
			parentID = monitorDir.ID
		case "cron":
			parentID = cronDir.ID
		case "email":
			parentID = emailDir.ID
		case "sms":
			parentID = smsDir.ID
		case "pay":
			parentID = payDir.ID
		}
		group.menu.Pid = parentID
		group.menu.IsVisible = models.AdminStatusEnabled
		group.menu.Status = models.AdminStatusEnabled
		savedMenu, merr := ensureAdminMenu(ctx, menus, group.menu)
		if merr != nil {
			return merr
		}
		allMenus = append(allMenus, savedMenu)
		for _, b := range group.buttons {
			b.Pid = savedMenu.ID
			b.IsVisible = models.AdminStatusEnabled
			b.Status = models.AdminStatusEnabled
			saved, bmerr := ensureAdminMenu(ctx, menus, b)
			if bmerr != nil {
				return bmerr
			}
			allMenus = append(allMenus, saved)
		}
	}
	for _, m := range allMenus {
		if err := ensureAdminRoleMenu(ctx, roleMenus, role.ID, m.ID); err != nil {
			return err
		}
	}
	return nil
}

func ensureAdminRole(ctx context.Context, roles *repositories.AdminRoleRepository, want models.AdminRole) (*models.AdminRole, error) {
	var role models.AdminRole
	err := roles.First(ctx, &role, "code = ?", want.Code)
	if err == nil {
		return &role, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := roles.Create(ctx, &want); err != nil {
		return nil, err
	}
	return &want, nil
}

func ensureAdminUser(ctx context.Context, users *repositories.AdminUserRepository) (*models.AdminUser, error) {
	var user models.AdminUser
	err := users.First(ctx, &user, "username = ?", models.AdminBuiltinUsername)
	if err == nil {
		return &user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	password := os.Getenv("AXON_ADMIN_INITIAL_PASSWORD")
	if password == "" {
		password = defaultAdminPassword
	}
	hash, err := crypt.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user = models.AdminUser{
		Username:     models.AdminBuiltinUsername,
		PasswordHash: hash,
		Nickname:     "超级管理员",
		Status:       models.AdminStatusEnabled,
	}
	if err := users.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func ensureAdminMenu(ctx context.Context, menus *repositories.AdminMenuRepository, want models.AdminMenu) (*models.AdminMenu, error) {
	var menu models.AdminMenu
	err := menus.First(ctx, &menu, "name = ?", want.Name)
	if err == nil {
		return &menu, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := menus.Create(ctx, &want); err != nil {
		return nil, err
	}
	return &want, nil
}

func ensureAdminUserRole(ctx context.Context, repo *repositories.AdminUserRoleRepository, userID, roleID uint64) error {
	var count int64
	if err := repo.DB().WithContext(ctx).Model(&models.AdminUserRole{}).
		Where("user_id = ? AND role_id = ?", userID, roleID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return repo.Create(ctx, &models.AdminUserRole{UserId: userID, RoleId: roleID})
}

func ensureAdminRoleMenu(ctx context.Context, repo *repositories.AdminRoleMenuRepository, roleID, menuID uint64) error {
	var count int64
	if err := repo.DB().WithContext(ctx).Model(&models.AdminRoleMenu{}).
		Where("role_id = ? AND menu_id = ?", roleID, menuID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return repo.Create(ctx, &models.AdminRoleMenu{RoleId: roleID, MenuId: menuID})
}

var _ = register("admin", func(app *axon.Application) seed.Seeder {
	return NewAdminSeeder(app)
})
