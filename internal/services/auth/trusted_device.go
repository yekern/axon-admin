package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

const trustedDeviceTTL = 30 * 24 * time.Hour

// TrustedDeviceItem 是「记住此设备」列表项(不返回令牌)。
type TrustedDeviceItem struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	LastIp     string `json:"last_ip"`
	LastSeenAt int64  `json:"last_seen_at"`
	ExpiresAt  int64  `json:"expires_at"`
	CreatedAt  int64  `json:"created_at"`
	Current    bool   `json:"current"`
}

func (s *Service) rememberDevice(ctx context.Context, userID uint64, currentToken, ip, userAgent string) (string, error) {
	if s == nil || s.app == nil || s.app.DB() == nil {
		return "", errors.New("admin auth: database unavailable")
	}
	now := time.Now()
	expiresAt := now.Add(trustedDeviceTTL).Unix()
	db := s.users.DB().WithContext(ctx)
	if token := strings.TrimSpace(currentToken); token != "" {
		var existing models.AdminTrustedDevice
		err := db.Where("user_id = ? AND token_hash = ?", userID, sha256Hex(token)).First(&existing).Error
		if err == nil {
			if err := db.Model(&models.AdminTrustedDevice{}).Where("id = ?", existing.ID).Updates(map[string]any{
				"last_ip":      ip,
				"last_seen_at": now.Unix(),
				"expires_at":   expiresAt,
			}).Error; err != nil {
				return "", err
			}
			return token, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return "", err
		}
	}
	token, err := newSessionNonce()
	if err != nil {
		return "", err
	}
	row := models.AdminTrustedDevice{
		UserId:     userID,
		TokenHash:  sha256Hex(token),
		Label:      deviceLabel(userAgent),
		LastIp:     ip,
		LastSeenAt: now.Unix(),
		ExpiresAt:  expiresAt,
	}
	if err := db.Create(&row).Error; err != nil {
		return "", err
	}
	return token, nil
}

// TrustedDevices 返回当前账号未过期的受信设备列表。
func (s *Service) TrustedDevices(ctx context.Context, identity *support.Identity, currentToken string) ([]TrustedDeviceItem, *axonhttp.Error) {
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	var rows []models.AdminTrustedDevice
	now := time.Now().Unix()
	if err := s.users.DB().WithContext(ctx).
		Where("user_id = ? AND expires_at > ?", access.User.ID, now).
		Order("last_seen_at DESC, created_at DESC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	currentHash := ""
	if strings.TrimSpace(currentToken) != "" {
		currentHash = sha256Hex(strings.TrimSpace(currentToken))
	}
	out := make([]TrustedDeviceItem, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		out = append(out, TrustedDeviceItem{
			ID:         strconv.FormatUint(row.ID, 10),
			Label:      row.Label,
			LastIp:     row.LastIp,
			LastSeenAt: row.LastSeenAt,
			ExpiresAt:  row.ExpiresAt,
			CreatedAt:  row.CreatedAt.Unix(),
			Current:    currentHash != "" && row.TokenHash == currentHash,
		})
	}
	return out, nil
}

// RevokeTrustedDevice 移除指定或全部受信设备；返回是否需要清除当前浏览器 cookie。
func (s *Service) RevokeTrustedDevice(ctx context.Context, identity *support.Identity, rawID string, all bool, currentToken string) (bool, *axonhttp.Error) {
	if s.demoProtected() {
		return false, shared.BadRequest("演示环境禁止修改受信设备")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return false, aerr
	}
	db := s.users.DB().WithContext(ctx)
	currentHash := ""
	if strings.TrimSpace(currentToken) != "" {
		currentHash = sha256Hex(strings.TrimSpace(currentToken))
	}
	if all {
		if err := db.Where("user_id = ?", access.User.ID).Delete(&models.AdminTrustedDevice{}).Error; err != nil {
			return false, shared.Internal(err)
		}
		return currentHash != "", nil
	}
	rawID = strings.TrimSpace(rawID)
	if rawID == "" {
		return false, shared.BadRequest("缺少设备 ID")
	}
	id, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil || id == 0 {
		return false, shared.BadRequest("无效的设备 ID")
	}
	var row models.AdminTrustedDevice
	if err := db.Where("id = ? AND user_id = ?", id, access.User.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, axonhttp.ErrNotFound
		}
		return false, shared.Internal(err)
	}
	if err := db.Delete(&row).Error; err != nil {
		return false, shared.Internal(err)
	}
	return currentHash != "" && row.TokenHash == currentHash, nil
}

func deviceLabel(ua string) string {
	u := ua
	browser := ""
	switch {
	case strings.Contains(u, "Edg/"):
		browser = "Edge"
	case strings.Contains(u, "Chrome/"):
		browser = "Chrome"
	case strings.Contains(u, "Firefox/"):
		browser = "Firefox"
	case strings.Contains(u, "Version/") && strings.Contains(u, "Safari/"):
		browser = "Safari"
	case strings.Contains(strings.ToLower(u), "curl/"):
		browser = "curl"
	}
	osName := ""
	switch {
	case strings.Contains(u, "Mac OS X") || strings.Contains(u, "Macintosh"):
		osName = "macOS"
	case strings.Contains(u, "Windows"):
		osName = "Windows"
	case strings.Contains(u, "Android"):
		osName = "Android"
	case strings.Contains(u, "iPhone") || strings.Contains(u, "iPad"):
		osName = "iOS"
	case strings.Contains(u, "Linux"):
		osName = "Linux"
	}
	switch {
	case browser != "" && osName != "":
		return browser + " · " + osName
	case browser != "":
		return browser
	case osName != "":
		return osName
	default:
		return "未知设备"
	}
}
