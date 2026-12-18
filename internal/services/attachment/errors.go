package attachment

import (
	nethttp "net/http"

	axonhttp "github.com/yekern/axon/http"
)

// 上传策略/分片错误码与前端 upload.ts 的 NON_RETRYABLE_CODES / MERGE_RETRY_CODES 对齐。
var (
	ErrSizeTooLarge    = &axonhttp.Error{Code: 20401, HTTP: nethttp.StatusRequestEntityTooLarge, Message: "文件大小超过限制"}
	ErrTypeNotAllowed  = &axonhttp.Error{Code: 20402, HTTP: nethttp.StatusUnprocessableEntity, Message: "文件类型不允许"}
	ErrRateLimited     = &axonhttp.Error{Code: 20403, HTTP: nethttp.StatusTooManyRequests, Message: "上传过于频繁，请稍后再试"}
	ErrQuotaExceeded   = &axonhttp.Error{Code: 20404, HTTP: nethttp.StatusTooManyRequests, Message: "当日上传配额已用完"}
	ErrChunkNotFound   = &axonhttp.Error{Code: 20405, HTTP: nethttp.StatusUnprocessableEntity, Message: "分片会话不存在或已过期"}
	ErrChunkMismatch   = &axonhttp.Error{Code: 20406, HTTP: nethttp.StatusUnprocessableEntity, Message: "分片校验失败"}
	ErrContentMismatch = &axonhttp.Error{Code: 20407, HTTP: nethttp.StatusUnprocessableEntity, Message: "文件内容与扩展名不符"}
	ErrChunkParams     = &axonhttp.Error{Code: 20408, HTTP: nethttp.StatusUnprocessableEntity, Message: "分片参数非法"}
)
