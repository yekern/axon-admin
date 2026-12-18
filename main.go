package main

import (
	"fmt"
	"os"

	"github.com/yekern/axon"
	"github.com/yekern/axon/bootstrap"

	"axon-admin/app"
	appconfig "axon-admin/config"
	"axon-admin/internal/services/rbac"
)

// version is set via -ldflags "-X main.version=..." by `axon build --version`.
var version = "0.1.0"

func main() {
	// 管理后台权限源通过 bootstrap.Options.Authorizer 注入（Provider 阶段不能
	// 替换核心依赖），其 Bind 由 Provider 阶段绑定 DB/cache。
	adminPermission := rbac.NewPermissionService()
	providers := make([]axon.Provider, 0, len(app.Providers)+1)
	providers = append(providers, adminPermission.Bind)
	providers = append(providers, app.Providers...)

	opts := bootstrap.Options{
		Name:           "axon-admin",
		Version:        version,
		Providers:      providers,
		Commands:       app.Commands,
		Configure:      app.Configure,
		ConfigSections: appconfig.Sections(),
		Authorizer:     adminPermission,
	}
	if err := bootstrap.Run(opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
