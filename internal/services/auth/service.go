// Package auth 实现管理后台端共享的登录、会话与个人中心业务逻辑。
package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/yekern/axon"
	axonauth "github.com/yekern/axon/auth"
	"github.com/yekern/axon/support"

	appconfig "axon-admin/config"
	"axon-admin/internal/repositories"
	attachmentsvc "axon-admin/internal/services/attachment"
	"axon-admin/internal/services/sysconfig"
)

// GuardName 是管理后台会话专用 JWT guard 名称。
const GuardName = "admin"

const (
	captchaThreshold = 3
	maxLoginFailures = 5
	loginFailWindow  = 15 * time.Minute
	loginLockWindow  = 15 * time.Minute
)

// Service 负责管理后台登录、刷新、登出与个人资料等业务逻辑。
type Service struct {
	app         *axon.Application
	users       *repositories.AdminUserRepository
	sys         *sysconfig.Service
	attachments *attachmentsvc.Service
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:         app,
		users:       repositories.NewAdminUserRepository(app),
		sys:         sysconfig.NewService(app),
		attachments: attachmentsvc.NewService(app),
	}
}

func (s *Service) manager() *axonauth.JWTManager {
	if s == nil || s.app == nil || s.app.JWT() == nil {
		return nil
	}
	return s.app.JWT().Get(GuardName)
}

func (s *Service) cacheGet(ctx context.Context, key string) (any, bool) {
	if s == nil || s.app == nil || s.app.Cache() == nil {
		return nil, false
	}
	return s.app.Cache().Get(ctx, key)
}

func (s *Service) cacheSet(ctx context.Context, key string, value any, ttl time.Duration) {
	if s == nil || s.app == nil || s.app.Cache() == nil {
		return
	}
	_ = s.app.Cache().Set(ctx, key, value, ttl)
}

func (s *Service) cacheDel(ctx context.Context, key string) {
	if s == nil || s.app == nil || s.app.Cache() == nil {
		return
	}
	_ = s.app.Cache().Delete(ctx, key)
}

func (s *Service) recordLoginFailure(ctx context.Context, username string) int {
	n := 1
	if v, ok := s.cacheGet(ctx, loginFailKey(username)); ok {
		n = cacheInt(v) + 1
	}
	if n >= maxLoginFailures {
		s.cacheSet(ctx, loginLockKey(username), true, loginLockWindow)
		s.cacheDel(ctx, loginFailKey(username))
		return n
	}
	s.cacheSet(ctx, loginFailKey(username), n, loginFailWindow)
	return n
}

func (s *Service) clearLoginFailures(ctx context.Context, username string) {
	s.cacheDel(ctx, loginFailKey(username))
	s.cacheDel(ctx, loginLockKey(username))
}

func newSessionNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (s *Service) demoProtected() bool { return appconfig.ProtectEnabled(s.app) }

func loginFailKey(username string) string {
	return "admin:login:fail:" + canonicalLoginUsername(username)
}
func loginLockKey(username string) string {
	return "admin:login:lock:" + canonicalLoginUsername(username)
}

func canonicalLoginUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func cacheInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case int32:
		return int(n)
	case uint64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func tokenExpiry(mgr interface {
	Parse(string) (*support.Identity, error)
}, token string) string {
	if id, err := mgr.Parse(token); err == nil && !id.ExpiresAt.IsZero() {
		return id.ExpiresAt.Format(time.RFC3339)
	}
	return time.Now().Add(2 * time.Hour).Format(time.RFC3339)
}
