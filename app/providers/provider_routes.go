package providers

import (
	approutes "axon-admin/app/routes"

	"github.com/yekern/axon"
	"github.com/yekern/axon/router"
)

// RouteServiceProvider mounts business middleware and HTTP/WebSocket routes.
// Middlewares is injected from app/middleware.go's Middleware() list so this
// package does not import the root app package (which imports providers).
type RouteServiceProvider struct {
	Middlewares func() []router.MiddlewareFunc
}

// Register installs middleware then registers the route groups.
func (p RouteServiceProvider) Register(app *axon.Application) error {
	r := app.Router()
	if p.Middlewares != nil {
		for _, mw := range p.Middlewares() {
			r.Use(mw)
		}
	}
	approutes.Register(r)
	approutes.RegisterFiles(r, app)
	return nil
}
