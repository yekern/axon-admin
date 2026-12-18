package admin

import "github.com/yekern/axon/router"

// AttachmentIDsRequest 是批量删除/恢复/彻底删除附件请求。
type AttachmentIDsRequest struct {
	IDs []string `json:"ids" validate:"required,min=1"`
}

// Bind binds and validates the request.
func (r *AttachmentIDsRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// DirectInitRequest 是直传/秒传初始化请求(秒传去重键为 sha256)。
type DirectInitRequest struct {
	Filename string `json:"filename" validate:"required,max=255"`
	Size     int64  `json:"size" validate:"gte=0"`
	Hash     string `json:"hash" validate:"max=64"`
	Module   string `json:"module" validate:"max=64"`
}

// Bind binds and validates the request.
func (r *DirectInitRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ChunkMergeRequest 是分片合并请求。
type ChunkMergeRequest struct {
	UploadID string `json:"upload_id" validate:"required,max=64"`
	Total    int    `json:"total" validate:"gte=1"`
	Filename string `json:"filename" validate:"required,max=255"`
	Module   string `json:"module" validate:"max=64"`
}

// Bind binds and validates the request.
func (r *ChunkMergeRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// ChunkAbortRequest 是分片会话中止请求。
type ChunkAbortRequest struct {
	UploadID string `json:"upload_id" validate:"required,max=64"`
}

// Bind binds and validates the request.
func (r *ChunkAbortRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// DirectTicketRequest 是直传完成/中止请求。
type DirectTicketRequest struct {
	Ticket string `json:"ticket" validate:"required,max=128"`
}

// Bind binds and validates the request.
func (r *DirectTicketRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
