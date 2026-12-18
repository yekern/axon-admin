package admin

import (
	"net/http"
	"net/url"

	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	monitorsvc "axon-admin/internal/services/monitor"
)

// MonitorHandler 处理运维监控接口。
type MonitorHandler struct {
	service *monitorsvc.Service
}

// NewMonitorHandler constructs MonitorHandler.
func NewMonitorHandler(service *monitorsvc.Service) *MonitorHandler {
	return &MonitorHandler{service: service}
}

// Info handles GET /admin/api/monitor/info.
func (h *MonitorHandler) Info(c *router.Context) {
	res, err := h.service.Info(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RedisKeys handles GET /admin/api/monitor/redis/keys.
func (h *MonitorHandler) RedisKeys(c *router.Context) {
	res, err := h.service.RedisKeys(c.Request.Context(), c.Identity(), c.Query("pattern"), queryInt(c, "limit", 100))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// RedisOverview handles GET /admin/api/monitor/redis/overview.
func (h *MonitorHandler) RedisOverview(c *router.Context) {
	res, err := h.service.RedisOverview(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// DeleteRedisKey handles POST /admin/api/monitor/redis/keys/delete.
func (h *MonitorHandler) DeleteRedisKey(c *router.Context) {
	var in adminreq.RedisDeleteRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.DeleteRedisKey(c.Request.Context(), c.Identity(), in.Key); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// SlowQueries handles GET /admin/api/monitor/mysql/slow.
func (h *MonitorHandler) SlowQueries(c *router.Context) {
	res, err := h.service.SlowQueries(c.Request.Context(), c.Identity(), queryInt(c, "limit", 50))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// LogFiles handles GET /admin/api/monitor/logs.
func (h *MonitorHandler) LogFiles(c *router.Context) {
	res, err := h.service.LogFiles(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// LogTail handles GET /admin/api/monitor/logs/tail.
func (h *MonitorHandler) LogTail(c *router.Context) {
	res, err := h.service.LogTail(c.Request.Context(), c.Identity(), c.Query("name"), queryInt(c, "lines", 200))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// DownloadLog handles GET /admin/api/monitor/logs/download.
func (h *MonitorHandler) DownloadLog(c *router.Context) {
	data, filename, err := h.service.DownloadLog(c.Request.Context(), c.Identity(), c.Query("name"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=\"log.txt\"; filename*=UTF-8''"+url.PathEscape(filename))
	c.Data(http.StatusOK, "application/octet-stream", data)
}
