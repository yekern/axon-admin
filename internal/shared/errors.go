// Package shared 存放跨服务域共享的无业务逻辑工具与错误定义。
package shared

import (
	nethttp "net/http"

	axonhttp "github.com/yekern/axon/http"
)

// 管理后台业务错误保留前端既有业务码语义，同时使用 Axon 标准信封与 HTTP 状态码。
var (
	ErrUnauthorized        = &axonhttp.Error{Code: 10002, HTTP: nethttp.StatusUnauthorized, Message: "登录已过期，请重新登录"}
	ErrBadCredentials      = &axonhttp.Error{Code: 10002, HTTP: nethttp.StatusUnauthorized, Message: "用户名或密码错误"}
	ErrCaptchaRequired     = &axonhttp.Error{Code: 10009, HTTP: nethttp.StatusUnprocessableEntity, Message: "请先完成图形验证码"}
	ErrCaptchaInvalid      = &axonhttp.Error{Code: 10010, HTTP: nethttp.StatusUnprocessableEntity, Message: "图形验证码错误或已过期"}
	ErrLocked              = &axonhttp.Error{Code: 10011, HTTP: nethttp.StatusTooManyRequests, Message: "登录失败次数过多，请 15 分钟后再试"}
	Err2FAChallengeInvalid = &axonhttp.Error{Code: 10012, HTTP: nethttp.StatusUnprocessableEntity, Message: "验证已过期，请重新登录"}
	Err2FACodeInvalid      = &axonhttp.Error{Code: 10013, HTTP: nethttp.StatusUnprocessableEntity, Message: "两步验证码错误"}
	ErrAccountDisabled     = &axonhttp.Error{Code: 10016, HTTP: nethttp.StatusForbidden, Message: "账号已停用"}
	ErrAccountExpired      = &axonhttp.Error{Code: 10016, HTTP: nethttp.StatusForbidden, Message: "账号已过期，请联系管理员"}
)

// BadRequest 返回带自定义提示的 10001 参数错误。
func BadRequest(message string) *axonhttp.Error {
	e := *axonhttp.ErrBadRequest
	if message != "" {
		e.Message = message
	}
	return &e
}

// Internal 包装底层错误为 10000 内部错误（底层错误仅记录日志）。
func Internal(err error) *axonhttp.Error {
	e := *axonhttp.ErrInternal
	e.Err = err
	return &e
}
