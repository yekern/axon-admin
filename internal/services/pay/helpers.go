// Package pay 实现支付渠道配置(微信支付/支付宝/Mock)、密钥加密脱敏与配置自检。
package pay

import (
	"net/url"
	"strconv"
	"strings"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/shared"
)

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
