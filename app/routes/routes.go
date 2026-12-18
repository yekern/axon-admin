package routes

import "github.com/yekern/axon/router"

// Register mounts every business route group that needs no application-scoped
// dependencies. Split new route domains into additional files in this package
// (e.g. admin.go, callbacks.go) and call them from here. Admin console routes
// require services built from the Application and are mounted by
// AdminServiceProvider via RegisterAdmin (see admin.go).
func Register(_ *router.Router) {}
