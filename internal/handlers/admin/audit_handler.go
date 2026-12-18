package admin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/router"

	auditsvc "axon-admin/internal/services/audit"
	"axon-admin/internal/shared"
)

// AuditHandler 处理操作日志与登录日志查询/导出接口。
type AuditHandler struct {
	service *auditsvc.Service
}

// NewAuditHandler constructs AuditHandler.
func NewAuditHandler(service *auditsvc.Service) *AuditHandler {
	return &AuditHandler{service: service}
}

func parseAuditQuery(c *router.Context) (auditsvc.Query, *axonhttp.Error) {
	q := auditsvc.Query{
		Query:     database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Module:    c.Query("module"),
		Username:  c.Query("username"),
		Action:    c.Query("action"),
		Success:   strings.ToUpper(strings.TrimSpace(c.Query("success"))),
		Path:      c.Query("path"),
		LoginOnly: parseBoolQuery(c.Query("login_only")),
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

// Page handles GET /admin/api/audit/log/page.
func (h *AuditHandler) Page(c *router.Context) {
	q, aerr := parseAuditQuery(c)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	res, err := h.service.List(c.Request.Context(), c.Identity(), q)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// Modules handles GET /admin/api/audit/log/modules.
func (h *AuditHandler) Modules(c *router.Context) {
	res, err := h.service.Modules(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Export handles GET /admin/api/audit/log/export.
func (h *AuditHandler) Export(c *router.Context) {
	q, aerr := parseAuditQuery(c)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	data, filename, err := h.service.Export(c.Request.Context(), c.Identity(), q, false)
	if err != nil {
		c.Fail(err)
		return
	}
	writeXLSX(c, data, filename)
}

// LoginExport handles GET /admin/api/audit/log/login/export.
func (h *AuditHandler) LoginExport(c *router.Context) {
	q, aerr := parseAuditQuery(c)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	data, filename, err := h.service.Export(c.Request.Context(), c.Identity(), q, true)
	if err != nil {
		c.Fail(err)
		return
	}
	writeXLSX(c, data, filename)
}

func writeXLSX(c *router.Context, data []byte, filename string) {
	c.Header("Content-Disposition", "attachment; filename=\"export.xlsx\"; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
