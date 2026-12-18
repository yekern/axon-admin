package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/router"
	"github.com/yekern/axon/support"
	"gorm.io/gorm"

	"axon-admin/internal/models"
	"axon-admin/internal/observability"
)

// ObservabilityMiddleware 采集全站请求流量并对管理后台写请求/登录请求写入审计日志。
func ObservabilityMiddleware() router.MiddlewareFunc {
	metrics := observability.Global()
	return func(c *router.Context) {
		start := time.Now()
		metrics.StartRequest()
		audit := shouldAudit(c.Request)
		var capture *captureWriter
		var origWriter gin.ResponseWriter
		var reqSnapshot, loginUsername string
		if audit {
			reqSnapshot, loginUsername = snapshotRequest(c)
			origWriter = c.Writer
			capture = &captureWriter{ResponseWriter: origWriter, limit: 8192}
			c.Writer = capture
		}
		c.Next()
		if origWriter != nil {
			c.Writer = origWriter
		}
		dur := time.Since(start)
		status := c.Writer.Status()
		if status == 0 {
			status = http.StatusOK
		}
		metrics.FinishRequest(c.Request.Method, c.Request.URL.Path, status, dur, requestID(c))
		if audit {
			var db *gorm.DB
			if v, ok := c.Get(support.DBKey); ok {
				db, _ = v.(*gorm.DB)
			}
			writeAudit(db, c, capture, reqSnapshot, loginUsername, status, dur)
		}
	}
}

func requestID(c *router.Context) string {
	if id := c.RequestID(); id != "" {
		return id
	}
	return c.GetHeader("X-Request-ID")
}

func shouldAudit(r *http.Request) bool {
	if r == nil {
		return false
	}
	if !strings.HasPrefix(r.URL.Path, "/admin/api/") {
		return false
	}
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}
	if strings.HasSuffix(r.URL.Path, "/auth/captcha") || strings.HasSuffix(r.URL.Path, "/auth/refresh") {
		return false
	}
	return true
}

type captureWriter struct {
	gin.ResponseWriter
	buf   bytes.Buffer
	limit int
}

func (w *captureWriter) Write(b []byte) (int, error) {
	if w.buf.Len() < w.limit {
		remain := w.limit - w.buf.Len()
		if len(b) > remain {
			w.buf.Write(b[:remain])
		} else {
			w.buf.Write(b)
		}
	}
	return w.ResponseWriter.Write(b)
}

func (w *captureWriter) WriteString(s string) (int, error) {
	if w.buf.Len() < w.limit {
		remain := w.limit - w.buf.Len()
		if len(s) > remain {
			w.buf.WriteString(s[:remain])
		} else {
			w.buf.WriteString(s)
		}
	}
	return w.ResponseWriter.WriteString(s)
}

func snapshotRequest(c *router.Context) (string, string) {
	r := c.Request
	query := sanitizeRawQuery(r.URL.RawQuery)
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	bodyText := ""
	loginUsername := ""
	if r.Body != nil {
		switch {
		case strings.HasPrefix(contentType, "multipart/form-data"):
			bodyText = "multipart/form-data (文件上传)"
		case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"):
			b, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(b))
			if vals, err := url.ParseQuery(string(b)); err == nil {
				m := map[string]any{}
				for k, v := range vals {
					if len(v) > 0 {
						if strings.EqualFold(k, "username") {
							loginUsername = v[0]
						}
						if sensitiveKey(k) || (strings.HasPrefix(r.URL.Path, "/admin/api/auth/") && (strings.EqualFold(k, "code") || strings.EqualFold(k, "captcha_code"))) {
							m[k] = "***"
						} else if len(v) == 1 {
							m[k] = v[0]
						} else {
							m[k] = v
						}
					}
				}
				clean := sanitizeValue(m)
				if strings.HasPrefix(r.URL.Path, "/admin/api/auth/") {
					if cm, ok := clean.(map[string]any); ok {
						for _, k := range []string{"code", "captcha_code"} {
							if _, exists := cm[k]; exists {
								cm[k] = "***"
							}
						}
					}
				}
				if raw, err := json.Marshal(clean); err == nil {
					bodyText = string(raw)
				}
			}
		default:
			b, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewReader(b))
			if len(b) > 0 {
				if strings.Contains(contentType, "json") || json.Valid(b) {
					var v any
					if err := json.Unmarshal(b, &v); err == nil {
						if m, ok := v.(map[string]any); ok {
							if u, ok := m["username"].(string); ok {
								loginUsername = u
							}
						}
						clean := sanitizeValue(v)
						if strings.HasPrefix(r.URL.Path, "/admin/api/auth/") {
							if m, ok := clean.(map[string]any); ok {
								for _, k := range []string{"code", "captcha_code"} {
									if _, exists := m[k]; exists {
										m[k] = "***"
									}
								}
							}
						}
						if out, err := json.Marshal(clean); err == nil {
							bodyText = truncate(string(out), 4096)
						}
					} else {
						bodyText = truncate(string(b), 1024)
					}
				} else {
					bodyText = "(non-JSON body omitted)"
				}
			}
		}
	}
	parts := make([]string, 0, 2)
	if query != "" {
		parts = append(parts, "query: "+query)
	}
	if bodyText != "" {
		parts = append(parts, "body: "+bodyText)
	}
	return strings.Join(parts, "\n"), loginUsername
}

func sanitizeValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return sanitizeMap(t)
	case []any:
		out := make([]any, len(t))
		for i := range t {
			out[i] = sanitizeValue(t[i])
		}
		return out
	default:
		return v
	}
}

func sanitizeMap(m map[string]any) map[string]any {
	configKeySensitive := false
	if ck, ok := m["config_key"].(string); ok && sensitiveConfigKey(ck) {
		configKeySensitive = true
	}
	out := make(map[string]any, len(m))
	for k, val := range m {
		if sensitiveKey(k) || (configKeySensitive && strings.EqualFold(k, "config_value")) {
			out[k] = "***"
			continue
		}
		if s, ok := val.(string); ok {
			if sanitized, ok := sanitizeJSONString(s); ok {
				out[k] = sanitized
				continue
			}
		}
		out[k] = sanitizeValue(val)
	}
	return out
}

func sanitizeJSONString(s string) (string, bool) {
	trimmed := strings.TrimSpace(s)
	if len(trimmed) < 2 || (trimmed[0] != '{' && trimmed[0] != '[') {
		return "", false
	}
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err != nil {
		return "", false
	}
	clean := sanitizeValue(v)
	out, err := json.Marshal(clean)
	if err != nil {
		return "", false
	}
	return string(out), true
}

func sanitizeRawQuery(raw string) string {
	if raw == "" {
		return ""
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return "(invalid query)"
	}
	keys := make([]string, 0, len(vals))
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		if sensitiveKey(k) {
			parts = append(parts, url.QueryEscape(k)+"=***")
			continue
		}
		for _, v := range vals[k] {
			parts = append(parts, url.QueryEscape(k)+"="+url.QueryEscape(v))
		}
	}
	return strings.Join(parts, "&")
}

func sensitiveConfigKey(k string) bool {
	if sensitiveKey(k) {
		return true
	}
	lk := strings.ToLower(strings.TrimSpace(k))
	return strings.HasSuffix(lk, "_key") || strings.HasSuffix(lk, ".key") || strings.Contains(lk, "access_key")
}

func sensitiveKey(k string) bool {
	lk := strings.ToLower(strings.TrimSpace(k))
	switch lk {
	case "password", "old_password", "new_password", "confirm_password", "secret", "token",
		"access_token", "refresh_token", "challenge_token", "secret_key", "webhook_secret", "private_key",
		"authorization", "cookie", "set-cookie", "api_v3_key", "merchant_private_key", "app_private_key",
		"alipay_public_key", "image_service_key", "image_service_salt", "app_secret", "secret_id",
		"secret_access_key", "access_key_secret", "api_key", "x-api-key", "credential", "credentials":
		return true
	}
	for _, suffix := range []string{"_password", "_secret", "_token", "_private_key", "_salt", "_credential"} {
		if strings.HasSuffix(lk, suffix) {
			return true
		}
	}
	return strings.Contains(lk, "password") || strings.Contains(lk, "secret") || strings.Contains(lk, "token") ||
		strings.Contains(lk, "private_key") || strings.Contains(lk, "api_key") || strings.Contains(lk, "credential")
}

func writeAudit(db *gorm.DB, c *router.Context, capture *captureWriter, reqSnapshot, loginUsername string, status int, dur time.Duration) {
	if db == nil {
		return
	}
	path := c.Request.URL.Path
	module, action := moduleAndAction(c.Request.Method, path)
	uid, username, guard := "", "", ""
	if id := c.Identity(); id != nil {
		uid, guard = id.UserID, id.Guard
		if uid != "" {
			dbCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			var u models.AdminUser
			if err := db.WithContext(dbCtx).Select("username").Where("id = ?", uid).First(&u).Error; err == nil {
				username = u.Username
			}
			cancel()
		}
	}
	if username == "" {
		username = loginUsername
	}
	if guard == "" && module == "auth" {
		guard = "admin"
	}
	reqBody := reqSnapshot
	respBody := ""
	respCode := 0
	success := "Y"
	if status >= 400 {
		success = "N"
	}
	if capture != nil {
		raw := capture.buf.Bytes()
		var env struct {
			Code *int `json:"code"`
		}
		if len(raw) > 0 && json.Unmarshal(raw, &env) == nil && env.Code != nil {
			respCode = *env.Code
			if respCode != 0 {
				success = "N"
			}
		} else if status >= 400 {
			respCode = status
		}
		if !strings.HasPrefix(path, "/admin/api/auth/") && len(raw) > 0 {
			var v any
			if json.Unmarshal(raw, &v) == nil {
				if out, err := json.Marshal(sanitizeValue(v)); err == nil {
					respBody = truncate(string(out), 4000)
				}
			} else {
				respBody = truncate(string(raw), 2000)
			}
		}
	}
	ip := c.ClientIP()
	ua := c.GetHeader("User-Agent")
	browser, osName := parseUserAgent(ua)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	row := models.AdminAuditLog{
		Module: module, Action: action, Method: c.Request.Method, Path: path,
		UserId: uid, Username: username, Guard: guard,
		IP: ip, IPRegion: ipRegion(ip), UserAgent: truncate(ua, 512), Browser: browser, OS: osName,
		ReqBody: reqBody, RespBody: respBody, RespCode: respCode, Success: success, CostMs: dur.Milliseconds(),
	}
	if err := db.WithContext(ctx).Create(&row).Error; err != nil {
		logger.WithContext(ctx).Warn("audit: write failed: " + err.Error())
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max
	for cut > 0 && cut < len(s) && (s[cut]&0xc0) == 0x80 {
		cut--
	}
	return s[:cut]
}

func ipRegion(ip string) string {
	parsed := net.ParseIP(strings.TrimSpace(ip))
	if parsed == nil {
		return ""
	}
	if parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast() || parsed.IsLinkLocalMulticast() {
		return "局域网"
	}
	return ""
}

func parseUserAgent(ua string) (browser, osName string) {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "edg/"):
		browser = "Edge " + versionAfter(ua, "Edg/")
	case strings.Contains(l, "chrome/"):
		browser = "Chrome " + versionAfter(ua, "Chrome/")
	case strings.Contains(l, "firefox/"):
		browser = "Firefox " + versionAfter(ua, "Firefox/")
	case strings.Contains(l, "safari/") && strings.Contains(l, "version/"):
		browser = "Safari " + versionAfter(ua, "Version/")
	case strings.Contains(l, "curl/"):
		browser = "curl " + versionAfter(ua, "curl/")
	}
	switch {
	case strings.Contains(l, "mac os x"), strings.Contains(l, "macintosh"):
		osName = "macOS"
	case strings.Contains(l, "windows nt"):
		osName = "Windows"
	case strings.Contains(l, "android"):
		osName = "Android"
	case strings.Contains(l, "iphone"), strings.Contains(l, "ipad"):
		osName = "iOS"
	case strings.Contains(l, "linux"):
		osName = "Linux"
	}
	return browser, osName
}

func versionAfter(ua, prefix string) string {
	idx := strings.Index(ua, prefix)
	if idx < 0 {
		return ""
	}
	rest := ua[idx+len(prefix):]
	for i, r := range rest {
		if r < '0' || r > '9' {
			if i == 0 {
				return ""
			}
			rest = rest[:i]
			break
		}
	}
	if dot := strings.IndexByte(rest, '.'); dot > 0 {
		rest = rest[:dot]
	}
	return rest
}

func moduleAndAction(method, path string) (string, string) {
	p := strings.TrimPrefix(path, "/admin/api/")
	p = strings.Trim(p, "/")
	segs := strings.Split(p, "/")
	module := "admin"
	if len(segs) > 0 {
		module = segs[0]
	}
	switch {
	case p == "brand":
		module = "site"
		return module, "保存站点品牌"
	case strings.HasPrefix(p, "site/security"):
		return "site", "保存安全设置"
	case strings.HasPrefix(p, "site/storage"):
		return "site", "保存存储设置"
	case strings.HasPrefix(p, "org/dept"):
		module = "dept"
	case strings.HasPrefix(p, "org/post"):
		module = "post"
	case strings.HasPrefix(p, "dict/type"), strings.HasPrefix(p, "dict/item"):
		module = "dict"
	case strings.HasPrefix(p, "storage/channel"):
		module = "storage"
	case strings.HasPrefix(p, "monitor/redis/keys/delete"):
		module = "monitor"
		return module, "删除缓存键"
	case strings.HasPrefix(p, "notify/alert"):
		module = "notify"
		return module, "保存告警设置"
	case strings.HasPrefix(p, "monitor/redis/keys"):
		module = "monitor"
		return module, "扫描缓存键"
	}
	if module == "auth" {
		last := segs[len(segs)-1]
		switch last {
		case "login":
			return "auth", "登录"
		case "logout":
			return "auth", "登出"
		case "refresh":
			return "auth", "刷新会话"
		case "profile":
			return "auth", "更新资料"
		case "change-password":
			return "auth", "修改密码"
		case "verify-password":
			return "auth", "校验密码"
		}
	}
	last := segs[len(segs)-1]
	verb := verbLabel(last, method)
	resource := resourceLabel(module, segs)
	action := verb
	if resource != "" {
		action = verb + resource
	}
	if action == "" {
		action = method + " " + path
	}
	return module, action
}

func verbLabel(last, method string) string {
	switch last {
	case "create", "add":
		return "新增"
	case "update", "edit":
		return "编辑"
	case "delete", "remove":
		return "删除"
	case "save":
		return "保存"
	case "publish":
		return "下发"
	case "revoke":
		return "收回"
	case "grant":
		return "授权"
	case "kick":
		return "强制下线"
	case "reset-2fa":
		return "重置两步验证"
	case "import":
		return "导入"
	case "export":
		return "导出"
	case "test":
		return "测试"
	case "preview":
		return "预览"
	case "test-send":
		return "测试发送"
	case "set-default":
		return "设为默认"
	case "toggle":
		return "切换状态"
	case "run":
		return "执行"
	case "read":
		return "标记已读"
	case "upload":
		return "上传"
	case "chunk", "merge", "abort", "init", "complete":
		return "分片上传"
	case "assign-permissions":
		return "分配权限"
	case "delete-redis-key":
		return "删除缓存键"
	default:
		if method == http.MethodDelete {
			return "删除"
		}
		return "操作"
	}
}

func resourceLabel(module string, segs []string) string {
	switch module {
	case "auth":
		return ""
	case "menu":
		return "菜单"
	case "user":
		return "用户"
	case "role":
		return "角色"
	case "dept":
		return "部门"
	case "post":
		return "岗位"
	case "dict":
		return "字典项"
	case "site":
		return "站点设置"
	case "clientconfig":
		return "客户端配置"
	case "attachment":
		return "附件"
	case "storage":
		return "存储渠道"
	case "notify":
		return "通知"
	case "audit":
		return "审计日志"
	case "monitor":
		return "监控项"
	case "cron":
		return "定时任务"
	case "email":
		return "邮件"
	case "sms":
		return "短信"
	case "oauth":
		return "三方登录渠道"
	case "pay":
		return "支付渠道"
	default:
		return module
	}
}
