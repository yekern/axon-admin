// Package oauth 实现三方登录渠道配置(微信/支付宝)、密钥加密脱敏与配置自检。
package oauth

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/shared"
)

func sensitiveExtraKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	if k == "" {
		return false
	}
	for _, needle := range []string{"secret", "private", "public_key", "token", "password"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return strings.HasSuffix(k, "_key") || strings.HasSuffix(k, ".key")
}

func decodeExtra(raw string) map[string]string {
	out := map[string]string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return out
	}
	for k, v := range parsed {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func maskExtraJSON(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	extra := decodeExtra(raw)
	if len(extra) == 0 {
		return "{}"
	}
	masked := make(map[string]string, len(extra))
	for k, v := range extra {
		if sensitiveExtraKey(k) && v != "" {
			masked[k] = maskedSecret
		} else {
			masked[k] = v
		}
	}
	b, err := json.Marshal(masked)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func (s *Service) mergeExtraJSON(existingRaw, incomingRaw string) (string, *axonhttp.Error) {
	if strings.TrimSpace(incomingRaw) == "" {
		return existingRaw, nil
	}
	var incoming map[string]any
	if err := json.Unmarshal([]byte(incomingRaw), &incoming); err != nil || incoming == nil {
		return "", shared.BadRequest("extra_json 必须是 JSON 对象")
	}
	base := decodeExtra(existingRaw)
	for rawKey, rawVal := range incoming {
		key := strings.TrimSpace(rawKey)
		if key == "" {
			continue
		}
		val, ok := rawVal.(string)
		if !ok {
			return "", shared.BadRequest("extra_json 字段值必须为字符串")
		}
		if sensitiveExtraKey(key) {
			trimmed := strings.TrimSpace(val)
			if trimmed == "" || trimmed == maskedSecret {
				// 留空/脱敏占位:保留已有值,不覆盖。
				continue
			}
			enc, err := s.encrypt(trimmed)
			if err != nil {
				return "", shared.Internal(err)
			}
			base[key] = enc
			continue
		}
		if strings.TrimSpace(val) == "" {
			delete(base, key)
		} else {
			base[key] = val
		}
	}
	if len(base) == 0 {
		return "", nil
	}
	b, err := json.Marshal(base)
	if err != nil {
		return "", shared.Internal(err)
	}
	return string(b), nil
}

func validHTTPURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func parseID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少渠道 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的渠道 ID")
	}
	return id, nil
}
