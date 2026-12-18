// Package providers 实现应用级 ServiceProvider 装配(由 app/providers.go 注册)。
package providers

import (
	appfactories "axon-admin/database/factories"
	appseeders "axon-admin/database/seeders"
	apppolicies "axon-admin/internal/policies"

	"github.com/yekern/axon"
)

// AppServiceProvider wires application-level factories, seeders, and policies
// into the Application-scoped registries.
type AppServiceProvider struct{}

// Register installs generated factories, seeders (with app-scoped DB/factory
// dependencies), and policies explicitly instead of relying on global init
// registries or package-level database variables.
func (AppServiceProvider) Register(app *axon.Application) error {
	appfactories.Bind(app)
	appseeders.Bind(app)
	apppolicies.Bind(app)
	return nil
}
