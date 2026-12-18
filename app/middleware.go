package app

import (
	appmw "axon-admin/app/middleware"

	"github.com/yekern/axon/router"
)

// Middleware lists business middleware, injected in order after the framework's
// fixed middleware chain (middleware.md §1). Generated middleware from
// `axon make middleware <subdir>/<Name>` lives under app/<subdir> as
// <Name>Middleware(); append it here to activate.
func Middleware() []router.MiddlewareFunc {
	return []router.MiddlewareFunc{appmw.ObservabilityMiddleware()}
}
