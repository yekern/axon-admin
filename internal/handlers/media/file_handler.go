// Package media 提供附件文件的公开访问与私有签名访问入口。
package media

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/yekern/axon/router"

	attachmentsvc "axon-admin/internal/services/attachment"
)

// FileHandler 处理 /storage/:id/:name(公开) 与 /files/:id(私有签名) 文件访问。
type FileHandler struct {
	service *attachmentsvc.Service
}

// NewFileHandler constructs FileHandler.
func NewFileHandler(service *attachmentsvc.Service) *FileHandler {
	return &FileHandler{service: service}
}

// Public handles GET /storage/:id/:name.
func (h *FileHandler) Public(c *router.Context) {
	id := c.Param("id")
	name := c.Param("name")
	rc, ct, modTime, aerr := h.service.OpenPublic(c.Request.Context(), id, name)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	serve(c, rc, ct, modTime, name, true)
}

// Private handles GET /files/:id?exp=&sig=&variant=.
func (h *FileHandler) Private(c *router.Context) {
	rc, ct, modTime, aerr := h.service.OpenPrivate(
		c.Request.Context(), c.Param("id"), c.Query("exp"), c.Query("sig"), c.Query("variant"),
	)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	serve(c, rc, ct, modTime, c.Param("id"), false)
}

func serve(c *router.Context, rc io.ReadCloser, ct string, modTime time.Time, name string, public bool) {
	defer rc.Close()
	c.Header("Content-Type", ct)
	c.Header("X-Content-Type-Options", "nosniff")
	if public {
		c.Header("Cache-Control", "public, max-age=3600")
	} else {
		c.Header("Cache-Control", "private, no-store")
	}
	if rs, ok := rc.(io.ReadSeeker); ok {
		http.ServeContent(c.Writer, c.Request, name, modTime, rs)
		return
	}
	data, err := io.ReadAll(rc)
	if err != nil {
		return
	}
	http.ServeContent(c.Writer, c.Request, name, modTime, bytes.NewReader(data))
}
