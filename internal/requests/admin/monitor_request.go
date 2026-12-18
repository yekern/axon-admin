package admin

import "github.com/yekern/axon/router"

// RedisDeleteRequest 是删除缓存键请求。
type RedisDeleteRequest struct {
	Key string `json:"key" validate:"required,max=512"`
}

// Bind binds and validates the request.
func (r *RedisDeleteRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
