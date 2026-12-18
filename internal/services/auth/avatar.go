package auth

import (
	"context"
	"net/url"
	"strings"
)

// resolveAvatarURL 把数据库中的头像引用(附件 ID 或已保存的 URL)解析成可访问的 URL。
func (s *Service) resolveAvatarURL(ctx context.Context, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if id := avatarIDFromReference(raw); id != "" {
		if s.attachments != nil {
			if resolved, ok := s.attachments.ResolveURL(ctx, id, ""); ok {
				return resolved
			}
		}
		return ""
	}
	if isAvatarURL(raw) {
		return raw
	}
	if s.attachments != nil {
		if resolved, ok := s.attachments.ResolveURL(ctx, raw, ""); ok {
			return resolved
		}
	}
	return ""
}

// avatarRefForForm 返回个人中心上传组件需要的附件 ID(兼容历史已存 URL 的数据)。
func avatarRefForForm(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if id := avatarIDFromReference(raw); id != "" {
		return id
	}
	return raw
}

// normalizeAvatarRef 在写入前将公开文件 URL 归一为附件 ID,外部 URL 保持原样。
func normalizeAvatarRef(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if id := avatarIDFromReference(raw); id != "" {
		return id
	}
	return raw
}

func isAvatarURL(raw string) bool {
	return strings.HasPrefix(raw, "http://") ||
		strings.HasPrefix(raw, "https://") ||
		strings.HasPrefix(raw, "/")
}

// avatarIDFromReference 提取 /storage/<id>/...、/files/<id> 中的附件 ID;
// 对于已经是纯附件 ID 的值原样返回。
func avatarIDFromReference(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if isAvatarURL(trimmed) {
		u, err := url.Parse(trimmed)
		if err != nil {
			return ""
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 2 && (parts[0] == "storage" || parts[0] == "files") {
			return parts[1]
		}
		return ""
	}
	return trimmed
}
