package rbac

import (
	"context"
	"time"

	"github.com/yekern/axon/cache"
	"github.com/yekern/axon/support"
)

// SessionTTL is the online marker lifetime; login/refresh extend it and kick/logout clear it.
const SessionTTL = 2 * time.Hour

const (
	sessionKeyPrefix       = "admin:online:"
	singleSessionKeyPrefix = "admin:single:"
)

// SessionRolePrefix marks the per-session nonce embedded in token Roles when
// single-session mode is active.
const SessionRolePrefix = "session:"

// SessionKey returns the cache key used to mark an admin user as online.
func SessionKey(userID string) string { return sessionKeyPrefix + userID }

func singleSessionKey(userID string) string { return singleSessionKeyPrefix + userID }

// TouchSession marks userID online (and refreshes the marker TTL).
func TouchSession(ctx context.Context, c cache.CacheInterface, userID string) {
	if c == nil || userID == "" {
		return
	}
	_ = c.Set(ctx, SessionKey(userID), true, SessionTTL)
}

// ClearSession removes the online marker, invalidating existing access tokens on
// the next protected request.
func ClearSession(ctx context.Context, c cache.CacheInterface, userID string) {
	if c == nil || userID == "" {
		return
	}
	_ = c.Delete(ctx, SessionKey(userID))
	_ = c.Delete(ctx, singleSessionKey(userID))
}

// SetSingleSession stores the active session nonce for single-session mode.
func SetSingleSession(ctx context.Context, c cache.CacheInterface, userID, nonce string) {
	if c == nil || userID == "" || nonce == "" {
		return
	}
	_ = c.Set(ctx, singleSessionKey(userID), nonce, SessionTTL)
}

// ClearSingleSession removes the active single-session nonce.
func ClearSingleSession(ctx context.Context, c cache.CacheInterface, userID string) {
	if c == nil || userID == "" {
		return
	}
	_ = c.Delete(ctx, singleSessionKey(userID))
}

// SingleSessionNonce returns the active single-session nonce when present.
func SingleSessionNonce(ctx context.Context, c cache.CacheInterface, userID string) (string, bool) {
	if c == nil || userID == "" {
		return "", false
	}
	v, ok := c.Get(ctx, singleSessionKey(userID))
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok && s != ""
}

// IdentityHasSessionRole reports whether identity carries the given session nonce.
func IdentityHasSessionRole(identity *support.Identity, nonce string) bool {
	if identity == nil || nonce == "" {
		return false
	}
	want := SessionRolePrefix + nonce
	for _, role := range identity.Roles {
		if role == want {
			return true
		}
	}
	return false
}

// IsOnline reports whether the user currently has an active admin session marker.
func IsOnline(ctx context.Context, c cache.CacheInterface, userID string) bool {
	if c == nil || userID == "" {
		return false
	}
	_, ok := c.Get(ctx, SessionKey(userID))
	return ok
}
