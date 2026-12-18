package middleware

import (
	"strings"
	"testing"
)

func TestSanitizeAndUserAgent(t *testing.T) {
	extra := map[string]any{
		"api_v3_key":         "v3secret",
		"image_service_key":  "imgkey",
		"image_service_salt": "imgsalt",
		"headers":            `{"Authorization":"Bearer abc","X-Test":"ok"}`,
		"extra_json":         `{"alipay_public_key":"pub","gateway":"https://example.com"}`,
		"config_key":         "storage.image_service_key",
		"config_value":       "plain-secret",
	}
	cleanExtra := sanitizeValue(extra).(map[string]any)
	for _, k := range []string{"api_v3_key", "image_service_key", "image_service_salt", "config_value"} {
		if cleanExtra[k] != "***" {
			t.Fatalf("%s not redacted: %#v", k, cleanExtra[k])
		}
	}
	headers, _ := cleanExtra["headers"].(string)
	if strings.Contains(headers, "Bearer abc") || !strings.Contains(headers, `"X-Test":"ok"`) {
		t.Fatalf("headers not recursively sanitized: %s", headers)
	}
	extraJSON, _ := cleanExtra["extra_json"].(string)
	if strings.Contains(extraJSON, `"pub"`) || !strings.Contains(extraJSON, "example.com") {
		t.Fatalf("extra_json not recursively sanitized: %s", extraJSON)
	}
	q := sanitizeRawQuery("page=1&token=abc&api_v3_key=xyz")
	if strings.Contains(q, "abc") || strings.Contains(q, "xyz") || !strings.Contains(q, "page=1") {
		t.Fatalf("query not sanitized: %q", q)
	}
	in := map[string]any{
		"username": "admin",
		"password": "p@ss",
		"nested":   map[string]any{"webhook_secret": "s3cr3t", "ok": "yes"},
	}
	clean := sanitizeValue(in).(map[string]any)
	if clean["password"] != "***" {
		t.Fatalf("password not redacted: %#v", clean)
	}
	nested := clean["nested"].(map[string]any)
	if nested["webhook_secret"] != "***" || nested["ok"] != "yes" {
		t.Fatalf("nested sanitize: %#v", nested)
	}
	browser, osName := parseUserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/152.0.0.0 Safari/537.36")
	if browser != "Chrome 152" || osName != "macOS" {
		t.Fatalf("ua parse browser=%q os=%q", browser, osName)
	}
	module, action := moduleAndAction("POST", "/admin/api/menu/create")
	if module != "menu" || action != "新增菜单" {
		t.Fatalf("module/action = %q/%q", module, action)
	}
	module, action = moduleAndAction("POST", "/admin/api/notify/alert")
	if module != "notify" || action != "保存告警设置" {
		t.Fatalf("notify alert module/action = %q/%q", module, action)
	}
	module, action = moduleAndAction("POST", "/admin/api/auth/login")
	if module != "auth" || action != "登录" {
		t.Fatalf("login module/action = %q/%q", module, action)
	}
	module, action = moduleAndAction("POST", "/admin/api/cron/task/test-send")
	if module != "cron" || action != "测试发送定时任务" {
		t.Fatalf("cron module/action = %q/%q", module, action)
	}
}
