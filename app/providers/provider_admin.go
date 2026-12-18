package providers

import (
	approutes "axon-admin/app/routes"
	adminhandlers "axon-admin/internal/handlers/admin"
	attachmentsvc "axon-admin/internal/services/attachment"
	auditsvc "axon-admin/internal/services/audit"
	authsvc "axon-admin/internal/services/auth"
	ccsvc "axon-admin/internal/services/clientconfig"
	cronsvc "axon-admin/internal/services/cron"
	deptsvc "axon-admin/internal/services/dept"
	dictsvc "axon-admin/internal/services/dict"
	emailsvc "axon-admin/internal/services/email"
	menusvc "axon-admin/internal/services/menu"
	monitorsvc "axon-admin/internal/services/monitor"
	notifysvc "axon-admin/internal/services/notify"
	oauthsvc "axon-admin/internal/services/oauth"
	paysvc "axon-admin/internal/services/pay"
	postsvc "axon-admin/internal/services/post"
	rolesvc "axon-admin/internal/services/role"
	shellsvc "axon-admin/internal/services/shell"
	sitesvc "axon-admin/internal/services/site"
	smssvc "axon-admin/internal/services/sms"
	storagesvc "axon-admin/internal/services/storage"
	usersvc "axon-admin/internal/services/user"

	"github.com/yekern/axon"
)

// AdminServiceProvider 构造管理后台端各域的 service 与 handler，并挂载
// /admin/api 路由。
type AdminServiceProvider struct{}

// Register 完成管理后台端的依赖装配与路由注册。
func (AdminServiceProvider) Register(app *axon.Application) error {
	approutes.RegisterAdmin(app.Router(), approutes.AdminHandlers{
		Auth:           adminhandlers.NewAuthHandler(authsvc.NewService(app)),
		Menu:           adminhandlers.NewMenuHandler(menusvc.NewService(app)),
		Shell:          adminhandlers.NewShellHandler(shellsvc.NewService(app)),
		User:           adminhandlers.NewUserHandler(usersvc.NewService(app)),
		Role:           adminhandlers.NewRoleHandler(rolesvc.NewService(app)),
		Dept:           adminhandlers.NewDeptHandler(deptsvc.NewService(app)),
		Post:           adminhandlers.NewPostHandler(postsvc.NewService(app)),
		Attachment:     adminhandlers.NewAttachmentHandler(attachmentsvc.NewService(app)),
		Dict:           adminhandlers.NewDictHandler(dictsvc.NewService(app)),
		Site:           adminhandlers.NewSiteHandler(sitesvc.NewService(app)),
		ClientConfig:   adminhandlers.NewClientConfigHandler(ccsvc.NewService(app)),
		StorageChannel: adminhandlers.NewStorageChannelHandler(storagesvc.NewService(app)),
		Notify:         adminhandlers.NewNotifyHandler(notifysvc.NewService(app)),
		Audit:          adminhandlers.NewAuditHandler(auditsvc.NewService(app)),
		Monitor:        adminhandlers.NewMonitorHandler(monitorsvc.NewService(app)),
		Cron:           adminhandlers.NewCronHandler(cronsvc.NewService(app)),
		Email:          adminhandlers.NewEmailHandler(emailsvc.NewService(app)),
		Sms:            adminhandlers.NewSmsHandler(smssvc.NewService(app)),
		OAuth:          adminhandlers.NewOAuthHandler(oauthsvc.NewService(app)),
		Pay:            adminhandlers.NewPayHandler(paysvc.NewService(app)),
	})
	return nil
}
