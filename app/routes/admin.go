package routes

import (
	adminhandlers "axon-admin/internal/handlers/admin"
	authsvc "axon-admin/internal/services/auth"

	"github.com/yekern/axon/router"
)

// AdminHandlers 由 AdminServiceProvider 注入的管理后台端 handler 集合。
type AdminHandlers struct {
	Auth           *adminhandlers.AuthHandler
	Menu           *adminhandlers.MenuHandler
	Shell          *adminhandlers.ShellHandler
	User           *adminhandlers.UserHandler
	Role           *adminhandlers.RoleHandler
	Dept           *adminhandlers.DeptHandler
	Post           *adminhandlers.PostHandler
	Attachment     *adminhandlers.AttachmentHandler
	Dict           *adminhandlers.DictHandler
	Site           *adminhandlers.SiteHandler
	ClientConfig   *adminhandlers.ClientConfigHandler
	StorageChannel *adminhandlers.StorageChannelHandler
	Notify         *adminhandlers.NotifyHandler
	Audit          *adminhandlers.AuditHandler
	Monitor        *adminhandlers.MonitorHandler
	Cron           *adminhandlers.CronHandler
	Email          *adminhandlers.EmailHandler
	Sms            *adminhandlers.SmsHandler
	OAuth          *adminhandlers.OAuthHandler
	Pay            *adminhandlers.PayHandler
}

// RegisterAdmin 挂载管理后台端 API（前缀 /admin/api）。公开 unsafe 路由显式
// 免 CSRF；受保护路由使用独立 admin JWT guard，权限路由走 Axon RBAC。
func RegisterAdmin(r *router.Router, h AdminHandlers) {
	g := r.Group("/admin/api")

	// 公开接口
	g.GET("/brand", h.Site.BrandGet).Name("admin.brand")
	g.GET("/auth/captcha", h.Auth.Captcha).Name("admin.auth.captcha")
	g.POST("/auth/login", h.Auth.Login).NoCSRF().Name("admin.auth.login")
	g.POST("/auth/refresh", h.Auth.Refresh).NoCSRF().Name("admin.auth.refresh")
	g.POST("/auth/2fa/login", h.Auth.Login2FA).NoCSRF().Name("admin.auth.2fa.login")
	g.POST("/auth/2fa/bind/setup", h.Auth.BindSetup).NoCSRF().Name("admin.auth.2fa.bind.setup")
	g.POST("/auth/2fa/bind/activate", h.Auth.BindActivate).NoCSRF().Name("admin.auth.2fa.bind.activate")

	// 需登录路由统一挂在受保护组下，共享 AuthRequired 与 admin JWT guard。
	auth := g.Group("").Auth().Guard(authsvc.GuardName)

	auth.POST("/auth/logout", h.Auth.Logout).Name("admin.auth.logout")
	auth.GET("/auth/userinfo", h.Auth.UserInfo).Name("admin.auth.userinfo")
	auth.GET("/auth/menus", h.Menu.Menus).Name("admin.auth.menus")
	auth.GET("/auth/profile", h.Auth.ProfileGet).Name("admin.auth.profile")
	auth.POST("/auth/profile", h.Auth.ProfileUpdate).Name("admin.auth.profile.update")
	auth.POST("/auth/change-password", h.Auth.ChangePassword).Name("admin.auth.change-password")
	auth.POST("/auth/verify-password", h.Auth.VerifyPassword).Name("admin.auth.verify-password")
	auth.GET("/auth/2fa/status", h.Auth.TwoFAStatus).Name("admin.auth.2fa.status")
	auth.POST("/auth/2fa/setup", h.Auth.Setup2FA).Name("admin.auth.2fa.setup")
	auth.POST("/auth/2fa/activate", h.Auth.Activate2FA).Name("admin.auth.2fa.activate")
	auth.POST("/auth/2fa/disable", h.Auth.Disable2FA).Name("admin.auth.2fa.disable")
	auth.POST("/auth/2fa/recovery-codes", h.Auth.RegenerateRecoveryCodes).Name("admin.auth.2fa.recovery-codes")
	auth.GET("/auth/trusted-devices", h.Auth.TrustedDevices).Name("admin.auth.trusted-devices")
	auth.POST("/auth/trusted-devices/revoke", h.Auth.RevokeTrustedDevice).Name("admin.auth.trusted-devices.revoke")

	// 菜单
	auth.GET("/menu/list", h.Menu.MenuList).Perm("permission:menu:list|permission:role:assignPermission|permission:user:assignPermission").Name("admin.menu.list")
	auth.GET("/menu/detail", h.Menu.MenuDetail).Perm("permission:menu:list").Name("admin.menu.detail")
	auth.POST("/menu/create", h.Menu.MenuCreate).Perm("permission:menu:add").Name("admin.menu.create")
	auth.POST("/menu/update", h.Menu.MenuUpdate).Perm("permission:menu:edit").Name("admin.menu.update")
	auth.POST("/menu/delete", h.Menu.MenuDelete).Perm("permission:menu:del").Name("admin.menu.delete")

	// 用户/组织
	auth.GET("/user/list", h.User.UserList).Perm("permission:user:list").Name("admin.user.list")
	auth.GET("/user/export", h.User.UserExport).Perm("permission:user:export").Name("admin.user.export")
	auth.POST("/user/create", h.User.UserCreate).Perm("permission:user:add").Name("admin.user.create")
	auth.POST("/user/update", h.User.UserUpdate).Perm("permission:user:edit").Name("admin.user.update")
	auth.POST("/user/delete", h.User.UserDelete).Perm("permission:user:delete").Name("admin.user.delete")
	auth.POST("/user/kick", h.User.UserKick).Perm("permission:user:kick").Name("admin.user.kick")
	auth.POST("/user/reset-2fa", h.User.UserReset2FA).Perm("permission:user:reset2fa").Name("admin.user.reset2fa")
	auth.GET("/user/extra-permissions", h.User.UserExtraPermissions).Perm("permission:user:assignPermission").Name("admin.user.extra-permissions")
	auth.POST("/user/extra-permissions/grant", h.User.UserExtraGrant).Perm("permission:user:assignPermission").Name("admin.user.extra-permissions.grant")
	auth.POST("/user/extra-permissions/revoke", h.User.UserExtraRevoke).Perm("permission:user:assignPermission").Name("admin.user.extra-permissions.revoke")

	auth.GET("/org/dept/tree", h.Dept.DeptTree).Name("admin.dept.tree")
	auth.POST("/org/dept/create", h.Dept.DeptCreate).Perm("permission:dept:create").Name("admin.dept.create")
	auth.POST("/org/dept/update", h.Dept.DeptUpdate).Perm("permission:dept:update").Name("admin.dept.update")
	auth.POST("/org/dept/delete", h.Dept.DeptDelete).Perm("permission:dept:delete").Name("admin.dept.delete")

	// 角色
	auth.GET("/role/list", h.Role.RoleList).Perm("permission:role:list").Name("admin.role.list")
	auth.GET("/role/all", h.Role.RoleAll).Name("admin.role.all")
	auth.POST("/role/create", h.Role.RoleCreate).Perm("permission:role:add").Name("admin.role.create")
	auth.POST("/role/update", h.Role.RoleUpdate).Perm("permission:role:edit").Name("admin.role.update")
	auth.POST("/role/delete", h.Role.RoleDelete).Perm("permission:role:delete").Name("admin.role.delete")
	auth.POST("/role/assign-permissions", h.Role.RoleAssignPermissions).Perm("permission:role:assignPermission").Name("admin.role.assign-permissions")
	auth.GET("/role/getMenusID", h.Role.RoleMenusID).Perm("permission:role:assignPermission").Name("admin.role.menus-id")
	auth.GET("/role/getDeptIDs", h.Role.RoleDeptIDs).Perm("permission:role:edit").Name("admin.role.dept-ids")

	// 岗位
	auth.GET("/org/post/list", h.Post.PostList).Name("admin.post.list")
	auth.POST("/org/post/create", h.Post.PostCreate).Perm("permission:post:create").Name("admin.post.create")
	auth.POST("/org/post/update", h.Post.PostUpdate).Perm("permission:post:update").Name("admin.post.update")
	auth.POST("/org/post/delete", h.Post.PostDelete).Perm("permission:post:delete").Name("admin.post.delete")

	// 数据字典
	auth.GET("/dict/type/list", h.Dict.TypeList).Perm("dict:type:list").Name("admin.dict.type.list")
	auth.GET("/dict/type/all", h.Dict.TypeAll).Perm("dict:type:list").Name("admin.dict.type.all")
	auth.POST("/dict/type/create", h.Dict.TypeCreate).Perm("dict:type:add").Name("admin.dict.type.create")
	auth.POST("/dict/type/update", h.Dict.TypeUpdate).Perm("dict:type:edit").Name("admin.dict.type.update")
	auth.POST("/dict/type/delete", h.Dict.TypeDelete).Perm("dict:type:delete").Name("admin.dict.type.delete")
	auth.GET("/dict/item/list", h.Dict.ItemList).Perm("dict:type:list").Name("admin.dict.item.list")
	auth.POST("/dict/item/create", h.Dict.ItemCreate).Perm("dict:item:add").Name("admin.dict.item.create")
	auth.POST("/dict/item/update", h.Dict.ItemUpdate).Perm("dict:item:edit").Name("admin.dict.item.update")
	auth.POST("/dict/item/delete", h.Dict.ItemDelete).Perm("dict:item:delete").Name("admin.dict.item.delete")
	auth.GET("/dict/item/template", h.Dict.ItemTemplate).Perm("dict:item:import").Name("admin.dict.item.template")
	auth.POST("/dict/item/import", h.Dict.ItemImport).Perm("dict:item:import").Name("admin.dict.item.import")

	// 站点设置
	auth.POST("/brand", h.Site.BrandSave).Perm("brand:save").Name("admin.brand.save")
	auth.GET("/site/security", h.Site.SecurityGet).Perm("site:settings:list").Name("admin.site.security.get")
	auth.POST("/site/security", h.Site.SecuritySave).Perm("site:security:save").Name("admin.site.security.save")
	auth.GET("/site/storage", h.Site.StorageGet).Perm("site:settings:list").Name("admin.site.storage.get")
	auth.POST("/site/storage", h.Site.StorageSave).Perm("site:storage:save").Name("admin.site.storage.save")

	// 客户端配置
	auth.GET("/clientconfig/list", h.ClientConfig.List).Perm("clientconfig:list").Name("admin.clientconfig.list")
	auth.GET("/clientconfig/candidates", h.ClientConfig.Candidates).Perm("clientconfig:add|clientconfig:edit").Name("admin.clientconfig.candidates")
	auth.POST("/clientconfig/publish", h.ClientConfig.Publish).Perm("clientconfig:add").Name("admin.clientconfig.publish")
	auth.POST("/clientconfig/save", h.ClientConfig.Save).Perm("clientconfig:add|clientconfig:edit").Name("admin.clientconfig.save")
	auth.POST("/clientconfig/delete", h.ClientConfig.Remove).Perm("clientconfig:remove").Name("admin.clientconfig.delete")

	// 附件/文件管理
	auth.GET("/attachment/page", h.Attachment.Page).Perm("attachment:list").Name("admin.attachment.page")
	auth.GET("/attachment/modules", h.Attachment.Modules).Perm("attachment:list").Name("admin.attachment.modules")
	auth.GET("/attachment/url", h.Attachment.Detail).Name("admin.attachment.url")
	auth.GET("/attachment/upload-config", h.Attachment.UploadConfig).Name("admin.attachment.upload-config")
	auth.POST("/attachment/upload", h.Attachment.Upload).Name("admin.attachment.upload")
	auth.POST("/attachment/chunk", h.Attachment.Chunk).Name("admin.attachment.chunk")
	auth.POST("/attachment/chunk/merge", h.Attachment.ChunkMerge).Name("admin.attachment.chunk.merge")
	auth.POST("/attachment/chunk/abort", h.Attachment.ChunkAbort).Name("admin.attachment.chunk.abort")
	auth.POST("/attachment/direct/init", h.Attachment.DirectInit).Name("admin.attachment.direct.init")
	auth.POST("/attachment/direct/complete", h.Attachment.DirectComplete).Name("admin.attachment.direct.complete")
	auth.POST("/attachment/direct/abort", h.Attachment.DirectAbort).Name("admin.attachment.direct.abort")
	auth.GET("/attachment/export", h.Attachment.Export).Perm("attachment:export").Name("admin.attachment.export")
	auth.POST("/attachment/delete", h.Attachment.Delete).Perm("attachment:attachment:delete").Name("admin.attachment.delete")
	auth.POST("/attachment/restore", h.Attachment.Restore).Perm("attachment:restore").Name("admin.attachment.restore")
	auth.POST("/attachment/purge", h.Attachment.Purge).Perm("attachment:purge").Name("admin.attachment.purge")

	// 存储渠道
	auth.GET("/storage/channel/list", h.StorageChannel.List).Perm("storage:channel:list").Name("admin.storage.channel.list")
	auth.POST("/storage/channel/create", h.StorageChannel.Create).Perm("storage:channel:add").Name("admin.storage.channel.create")
	auth.POST("/storage/channel/update", h.StorageChannel.Update).Perm("storage:channel:edit").Name("admin.storage.channel.update")
	auth.POST("/storage/channel/delete", h.StorageChannel.Delete).Perm("storage:channel:delete").Name("admin.storage.channel.delete")
	auth.POST("/storage/channel/set-default", h.StorageChannel.SetDefault).Perm("storage:channel:setDefault").Name("admin.storage.channel.set-default")
	auth.POST("/storage/channel/test", h.StorageChannel.Test).Perm("storage:channel:edit").Name("admin.storage.channel.test")

	// 后台壳
	auth.GET("/dashboard/overview", h.Shell.Overview).Name("admin.dashboard.overview")
	auth.GET("/notify/list", h.Notify.List).Name("admin.notify.list")
	auth.GET("/notify/unread", h.Notify.Unread).Name("admin.notify.unread")
	auth.POST("/notify/read", h.Notify.Read).Name("admin.notify.read")
	auth.GET("/notify/page", h.Notify.Page).Perm("notify:view").Name("admin.notify.page")
	auth.POST("/notify/create", h.Notify.Create).Perm("notify:create").Name("admin.notify.create")
	auth.GET("/notify/alert", h.Notify.AlertGet).Perm("notify:view").Name("admin.notify.alert.get")
	auth.POST("/notify/alert", h.Notify.AlertSave).Perm("notify:alert:save").Name("admin.notify.alert.save")

	// 审计日志
	auth.GET("/audit/log/page", h.Audit.Page).Perm("audit:log:list|audit:login:list").Name("admin.audit.log.page")
	auth.GET("/audit/log/modules", h.Audit.Modules).Perm("audit:log:list").Name("admin.audit.log.modules")
	auth.GET("/audit/log/export", h.Audit.Export).Perm("audit:log:export").Name("admin.audit.log.export")
	auth.GET("/audit/log/login/export", h.Audit.LoginExport).Perm("audit:login:export").Name("admin.audit.login.export")

	// 运维监控
	auth.GET("/monitor/info", h.Monitor.Info).Perm("monitor:info:list").Name("admin.monitor.info")
	auth.GET("/monitor/mysql/slow", h.Monitor.SlowQueries).Perm("monitor:info:list").Name("admin.monitor.mysql.slow")
	auth.GET("/monitor/redis/keys", h.Monitor.RedisKeys).Perm("monitor:cache:list").Name("admin.monitor.redis.keys")
	auth.GET("/monitor/redis/overview", h.Monitor.RedisOverview).Perm("monitor:cache:list").Name("admin.monitor.redis.overview")
	auth.POST("/monitor/redis/keys/delete", h.Monitor.DeleteRedisKey).Perm("monitor:cache:delete").Name("admin.monitor.redis.delete")
	auth.GET("/monitor/logs", h.Monitor.LogFiles).Perm("monitor:log:list").Name("admin.monitor.logs")
	auth.GET("/monitor/logs/tail", h.Monitor.LogTail).Perm("monitor:log:view").Name("admin.monitor.logs.tail")
	auth.GET("/monitor/logs/download", h.Monitor.DownloadLog).Perm("monitor:log:view").Name("admin.monitor.logs.download")

	// 定时任务
	auth.GET("/cron/task/page", h.Cron.Page).Perm("cron:task:list").Name("admin.cron.task.page")
	auth.GET("/cron/task/actions", h.Cron.Actions).Perm("cron:task:list").Name("admin.cron.task.actions")
	auth.POST("/cron/task/create", h.Cron.Create).Perm("cron:task:add").Name("admin.cron.task.create")
	auth.POST("/cron/task/update", h.Cron.Update).Perm("cron:task:edit").Name("admin.cron.task.update")
	auth.POST("/cron/task/delete", h.Cron.Delete).Perm("cron:task:delete").Name("admin.cron.task.delete")
	auth.POST("/cron/task/toggle", h.Cron.Toggle).Perm("cron:task:toggle").Name("admin.cron.task.toggle")
	auth.POST("/cron/task/run", h.Cron.Run).Perm("cron:task:run").Name("admin.cron.task.run")
	auth.GET("/cron/log/page", h.Cron.LogPage).Perm("cron:log:list").Name("admin.cron.log.page")

	// 邮件
	auth.GET("/email/channel/list", h.Email.ChannelList).Perm("email:channel:list|email:template:list|email:log:list").Name("admin.email.channel.list")
	auth.POST("/email/channel/create", h.Email.ChannelCreate).Perm("email:channel:add").Name("admin.email.channel.create")
	auth.POST("/email/channel/update", h.Email.ChannelUpdate).Perm("email:channel:edit").Name("admin.email.channel.update")
	auth.POST("/email/channel/delete", h.Email.ChannelDelete).Perm("email:channel:delete").Name("admin.email.channel.delete")
	auth.POST("/email/channel/set-default", h.Email.ChannelSetDefault).Perm("email:channel:setDefault").Name("admin.email.channel.set-default")
	auth.GET("/email/template/page", h.Email.TemplatePage).Perm("email:template:list").Name("admin.email.template.page")
	auth.POST("/email/template/create", h.Email.TemplateCreate).Perm("email:template:add").Name("admin.email.template.create")
	auth.POST("/email/template/update", h.Email.TemplateUpdate).Perm("email:template:edit").Name("admin.email.template.update")
	auth.POST("/email/template/delete", h.Email.TemplateDelete).Perm("email:template:delete").Name("admin.email.template.delete")
	auth.POST("/email/template/preview", h.Email.TemplatePreview).Perm("email:template:testSend").Name("admin.email.template.preview")
	auth.POST("/email/template/test-send", h.Email.TemplateTestSend).Perm("email:template:testSend").Name("admin.email.template.test-send")
	auth.GET("/email/log/page", h.Email.LogPage).Perm("email:log:list").Name("admin.email.log.page")

	// 短信
	auth.GET("/sms/channel/list", h.Sms.ChannelList).Perm("sms:channel:list|sms:template:list|sms:log:list").Name("admin.sms.channel.list")
	auth.POST("/sms/channel/create", h.Sms.ChannelCreate).Perm("sms:channel:add").Name("admin.sms.channel.create")
	auth.POST("/sms/channel/update", h.Sms.ChannelUpdate).Perm("sms:channel:edit").Name("admin.sms.channel.update")
	auth.POST("/sms/channel/delete", h.Sms.ChannelDelete).Perm("sms:channel:delete").Name("admin.sms.channel.delete")
	auth.POST("/sms/channel/set-default", h.Sms.ChannelSetDefault).Perm("sms:channel:setDefault").Name("admin.sms.channel.set-default")
	auth.GET("/sms/template/page", h.Sms.TemplatePage).Perm("sms:template:list").Name("admin.sms.template.page")
	auth.POST("/sms/template/create", h.Sms.TemplateCreate).Perm("sms:template:add").Name("admin.sms.template.create")
	auth.POST("/sms/template/update", h.Sms.TemplateUpdate).Perm("sms:template:edit").Name("admin.sms.template.update")
	auth.POST("/sms/template/delete", h.Sms.TemplateDelete).Perm("sms:template:delete").Name("admin.sms.template.delete")
	auth.POST("/sms/template/test-send", h.Sms.TemplateTestSend).Perm("sms:template:testSend").Name("admin.sms.template.test-send")
	auth.GET("/sms/log/page", h.Sms.LogPage).Perm("sms:log:list").Name("admin.sms.log.page")

	// 三方登录渠道
	auth.GET("/oauth/channel/list", h.OAuth.List).Perm("oauth:channel:list").Name("admin.oauth.channel.list")
	auth.POST("/oauth/channel/create", h.OAuth.Create).Perm("oauth:channel:create").Name("admin.oauth.channel.create")
	auth.POST("/oauth/channel/update", h.OAuth.Update).Perm("oauth:channel:update").Name("admin.oauth.channel.update")
	auth.POST("/oauth/channel/delete", h.OAuth.Delete).Perm("oauth:channel:delete").Name("admin.oauth.channel.delete")
	auth.POST("/oauth/channel/test", h.OAuth.Test).Perm("oauth:channel:update").Name("admin.oauth.channel.test")

	// 支付渠道
	auth.GET("/pay/channel/list", h.Pay.List).Perm("pay:channel:list").Name("admin.pay.channel.list")
	auth.POST("/pay/channel/create", h.Pay.Create).Perm("pay:channel:add").Name("admin.pay.channel.create")
	auth.POST("/pay/channel/update", h.Pay.Update).Perm("pay:channel:edit").Name("admin.pay.channel.update")
	auth.POST("/pay/channel/delete", h.Pay.Delete).Perm("pay:channel:delete").Name("admin.pay.channel.delete")
	auth.POST("/pay/channel/test", h.Pay.Test).Perm("pay:channel:edit").Name("admin.pay.channel.test")
}
