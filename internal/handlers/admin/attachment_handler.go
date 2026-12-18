package admin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	attachmentsvc "axon-admin/internal/services/attachment"
	"axon-admin/internal/shared"
)

// AttachmentHandler 处理附件管理、上传、分片与导出接口。
type AttachmentHandler struct {
	service *attachmentsvc.Service
}

// NewAttachmentHandler constructs AttachmentHandler.
func NewAttachmentHandler(service *attachmentsvc.Service) *AttachmentHandler {
	return &AttachmentHandler{service: service}
}

func parseAttachmentQuery(c *router.Context) (attachmentsvc.PageQuery, *axonhttp.Error) {
	q := attachmentsvc.PageQuery{
		Query:     database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Keyword:   c.Query("keyword"),
		Module:    c.Query("module"),
		Storage:   c.Query("storage"),
		Source:    c.Query("source"),
		MediaType: c.Query("media_type"),
		Trashed:   parseBoolQuery(c.Query("trashed")),
	}
	if raw := strings.TrimSpace(c.Query("start_at")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return q, shared.BadRequest("开始时间格式无效")
		}
		q.StartAt = n
	}
	if raw := strings.TrimSpace(c.Query("end_at")); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return q, shared.BadRequest("结束时间格式无效")
		}
		q.EndAt = n
	}
	return q, nil
}

// Page handles GET /admin/api/attachment/page.
func (h *AttachmentHandler) Page(c *router.Context) {
	q, aerr := parseAttachmentQuery(c)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	res, aerr := h.service.Page(c.Request.Context(), c.Identity(), q)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// Modules handles GET /admin/api/attachment/modules.
func (h *AttachmentHandler) Modules(c *router.Context) {
	res, aerr := h.service.Modules(c.Request.Context(), c.Identity())
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// Detail handles GET /admin/api/attachment/url?id=.
func (h *AttachmentHandler) Detail(c *router.Context) {
	res, aerr := h.service.Get(c.Request.Context(), c.Identity(), c.Query("id"))
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// Delete handles POST /admin/api/attachment/delete.
func (h *AttachmentHandler) Delete(c *router.Context) {
	var in adminreq.AttachmentIDsRequest
	if !in.Bind(c) {
		return
	}
	n, aerr := h.service.Delete(c.Request.Context(), c.Identity(), in.IDs)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(attachmentsvc.DeleteResult{Deleted: n})
}

// Restore handles POST /admin/api/attachment/restore.
func (h *AttachmentHandler) Restore(c *router.Context) {
	var in adminreq.AttachmentIDsRequest
	if !in.Bind(c) {
		return
	}
	n, aerr := h.service.Restore(c.Request.Context(), c.Identity(), in.IDs)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(attachmentsvc.RestoreResult{Restored: n})
}

// Purge handles POST /admin/api/attachment/purge.
func (h *AttachmentHandler) Purge(c *router.Context) {
	var in adminreq.AttachmentIDsRequest
	if !in.Bind(c) {
		return
	}
	n, aerr := h.service.Purge(c.Request.Context(), c.Identity(), in.IDs)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(attachmentsvc.PurgeResult{Purged: n})
}

// Export handles GET /admin/api/attachment/export.
func (h *AttachmentHandler) Export(c *router.Context) {
	q, aerr := parseAttachmentQuery(c)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	data, filename, aerr := h.service.Export(c.Request.Context(), c.Identity(), q)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\"attachments.xlsx\"; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// UploadConfig handles GET /admin/api/attachment/upload-config.
func (h *AttachmentHandler) UploadConfig(c *router.Context) {
	res, aerr := h.service.UploadConfig(c.Request.Context(), c.Identity())
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// Upload handles POST /admin/api/attachment/upload (multipart file + query module).
func (h *AttachmentHandler) Upload(c *router.Context) {
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		c.Fail(shared.BadRequest("请选择要上传的文件"))
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.Fail(shared.BadRequest("无法读取上传文件"))
		return
	}
	defer f.Close()
	res, aerr := h.service.Upload(c.Request.Context(), c.Identity(), fh.Filename, fh.Size, c.Query("module"), f)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// Chunk handles POST /admin/api/attachment/chunk (multipart file + query upload_id/index/total).
func (h *AttachmentHandler) Chunk(c *router.Context) {
	index, err1 := strconv.Atoi(c.Query("index"))
	total, err2 := strconv.Atoi(c.Query("total"))
	if err1 != nil || err2 != nil {
		c.Fail(attachmentsvc.ErrChunkParams)
		return
	}
	fh, err := c.FormFile("file")
	if err != nil || fh == nil {
		c.Fail(attachmentsvc.ErrChunkParams)
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.Fail(shared.BadRequest("无法读取分片文件"))
		return
	}
	defer f.Close()
	res, aerr := h.service.UploadChunk(c.Request.Context(), c.Identity(), c.Query("upload_id"), index, total, fh.Size, f)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// ChunkMerge handles POST /admin/api/attachment/chunk/merge.
func (h *AttachmentHandler) ChunkMerge(c *router.Context) {
	var in adminreq.ChunkMergeRequest
	if !in.Bind(c) {
		return
	}
	res, aerr := h.service.MergeChunks(c.Request.Context(), c.Identity(), in.UploadID, in.Total, in.Filename, in.Module)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// ChunkAbort handles POST /admin/api/attachment/chunk/abort.
func (h *AttachmentHandler) ChunkAbort(c *router.Context) {
	var in adminreq.ChunkAbortRequest
	if !in.Bind(c) {
		return
	}
	if aerr := h.service.AbortChunk(c.Request.Context(), c.Identity(), in.UploadID); aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(attachmentsvc.AbortResult{Aborted: true})
}

// DirectInit handles POST /admin/api/attachment/direct/init.
func (h *AttachmentHandler) DirectInit(c *router.Context) {
	var in adminreq.DirectInitRequest
	if !in.Bind(c) {
		return
	}
	res, aerr := h.service.DirectInit(c.Request.Context(), c.Identity(), in.Filename, in.Size, in.Hash, in.Module)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

// DirectComplete handles POST /admin/api/attachment/direct/complete.
func (h *AttachmentHandler) DirectComplete(c *router.Context) {
	var in adminreq.DirectTicketRequest
	if !in.Bind(c) {
		return
	}
	if aerr := h.service.DirectComplete(c.Request.Context(), c.Identity(), in.Ticket); aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(nil)
}

// DirectAbort handles POST /admin/api/attachment/direct/abort.
func (h *AttachmentHandler) DirectAbort(c *router.Context) {
	var in adminreq.DirectTicketRequest
	if !in.Bind(c) {
		return
	}
	if aerr := h.service.DirectAbort(c.Request.Context(), c.Identity(), in.Ticket); aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(attachmentsvc.AbortResult{Aborted: true})
}
