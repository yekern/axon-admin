package admin

import (
	"github.com/yekern/axon/router"
)

// ClientConfigRequest is a validated request DTO. Adjust fields and validate
// tags as needed; c.BindAndValidate reports localized field errors on failure.
type ClientConfigRequest struct {
}

// Bind binds the current request into r and validates it. It writes the error
// envelope itself and returns false on failure.
func (r *ClientConfigRequest) Bind(c *router.Context) bool {
	return c.BindAndValidate(r)
}
