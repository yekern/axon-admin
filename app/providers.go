package app

import (
	"axon-admin/app/console"
	"axon-admin/app/providers"

	"github.com/yekern/axon"
)

// ServiceProvider is one unit of business wiring. The framework kernel
// (bootstrap.Bootstrap) assembles built-in abilities first; these providers run
// afterwards in order to mount routes, register events/tasks, or override
// defaults. Implement Register and add an instance to providerList below.
type ServiceProvider interface {
	Register(app *axon.Application) error
}

// Providers is the ordered list of business service providers.
var Providers = providerList(
	providers.AppServiceProvider{},
	providers.RouteServiceProvider{Middlewares: Middleware},
	providers.AdminServiceProvider{},
	providers.EventServiceProvider{},
	providers.JobServiceProvider{},
	providers.CronServiceProvider{},
	providers.DemoServiceProvider{},
)

func providerList(providers ...ServiceProvider) []axon.Provider {
	out := make([]axon.Provider, 0, len(providers))
	for _, p := range providers {
		out = append(out, p.Register)
	}
	return out
}

// Commands lists the business CLI commands (core-architecture §6). Each
// provider is registered on the root command; a command that calls boot() is
// automatically torn down after it returns.
var Commands = []axon.CommandProvider{
	console.NewToken(),
	console.NewWorker(),
	console.NewDemoReset(),
}
