package auth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

const (
	challengeTTL    = 5 * time.Minute
	challengeVerify = "verify"
	challengeBind   = "bind"
	challengePrefix = "admin:2fa:challenge:"
)

const max2FAAttempts = 5

type twoFAChallenge struct {
	UserID    uint64 `json:"user_id"`
	Kind      string `json:"kind"`
	CreatedAt int64  `json:"created_at"`
	Attempts  int    `json:"attempts,omitempty"`
}

func (s *Service) loginSecondFactorKind(ctx context.Context, userID uint64, security sysconfig.SecuritySettings) (string, error) {
	if !security.TotpEnabled {
		return "", nil
	}
	var row models.AdminUserTotp
	err := s.users.DB().WithContext(ctx).Where("user_id = ?", userID).First(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", err
	}
	if err == nil && row.ActivatedAt > 0 {
		return challengeVerify, nil
	}
	if security.Require2FA {
		return challengeBind, nil
	}
	return "", nil
}

func (s *Service) createChallenge(ctx context.Context, userID uint64, kind string) (string, error) {
	if s.app == nil || s.app.Cache() == nil {
		return "", errors.New("admin auth: cache unavailable")
	}
	token, err := newSessionNonce()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(twoFAChallenge{UserID: userID, Kind: kind, CreatedAt: time.Now().Unix()})
	if err != nil {
		return "", err
	}
	if err := s.app.Cache().Set(ctx, challengePrefix+token, string(data), challengeTTL); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) getChallenge(ctx context.Context, token string) (*twoFAChallenge, *axonhttp.Error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, shared.Err2FAChallengeInvalid
	}
	raw, ok := s.cacheGet(ctx, challengePrefix+token)
	if !ok {
		return nil, shared.Err2FAChallengeInvalid
	}
	var data []byte
	switch v := raw.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return nil, shared.Err2FAChallengeInvalid
	}
	var ch twoFAChallenge
	if err := json.Unmarshal(data, &ch); err != nil || ch.UserID == 0 || ch.Kind == "" {
		return nil, shared.Err2FAChallengeInvalid
	}
	return &ch, nil
}

func (s *Service) consumeChallenge(ctx context.Context, token string) {
	s.cacheDel(ctx, challengePrefix+strings.TrimSpace(token))
}

// recordChallengeFailure 累计验证失败次数;超过上限后作废挑战,返回是否仍可继续尝试。
func (s *Service) recordChallengeFailure(ctx context.Context, token string, ch *twoFAChallenge) bool {
	ch.Attempts++
	if ch.Attempts >= max2FAAttempts {
		s.consumeChallenge(ctx, token)
		return false
	}
	remaining := challengeTTL - time.Since(time.Unix(ch.CreatedAt, 0))
	if remaining <= 0 {
		s.consumeChallenge(ctx, token)
		return false
	}
	if s.app != nil && s.app.Cache() != nil {
		if data, err := json.Marshal(ch); err == nil {
			_ = s.app.Cache().Set(ctx, challengePrefix+strings.TrimSpace(token), string(data), remaining)
		}
	}
	return true
}

// Login2FA 完成登录第二步(动态码或恢复码)，成功签发会话。
func (s *Service) Login2FA(ctx context.Context, challengeToken, code string, rememberDevice bool, ip, userAgent, currentDeviceToken string) (*LoginResult, string, *axonhttp.Error) {
	ch, aerr := s.getChallenge(ctx, challengeToken)
	if aerr != nil {
		return nil, "", aerr
	}
	if ch.Kind != challengeVerify {
		return nil, "", shared.Err2FAChallengeInvalid
	}
	var user models.AdminUser
	if err := s.users.FirstByID(ctx, ch.UserID, &user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", shared.Err2FAChallengeInvalid
		}
		return nil, "", shared.Internal(err)
	}
	if user.Status != models.AdminStatusEnabled {
		return nil, "", shared.ErrAccountDisabled
	}
	if user.ExpiresAt > 0 && user.ExpiresAt <= time.Now().Unix() {
		return nil, "", shared.ErrAccountExpired
	}
	ok, verr := s.verifySecondFactorCode(ctx, user.ID, code, true)
	if verr != nil {
		return nil, "", verr
	}
	if !ok {
		if s.recordChallengeFailure(ctx, challengeToken, ch) {
			return nil, "", shared.Err2FACodeInvalid
		}
		return nil, "", shared.Err2FAChallengeInvalid
	}
	s.consumeChallenge(ctx, challengeToken)
	security, serr := s.sys.Security(ctx)
	if serr != nil {
		return nil, "", shared.Internal(serr)
	}
	return s.finishLogin(ctx, user, security, rememberDevice, ip, userAgent, currentDeviceToken)
}

// BindSetup 登录内强制绑定第一步:返回新密钥与 otpauth URL(覆盖未激活的旧密钥)。
func (s *Service) BindSetup(ctx context.Context, challengeToken string) (string, string, *axonhttp.Error) {
	if s.demoProtected() {
		return "", "", shared.BadRequest("演示环境禁止绑定两步验证")
	}
	ch, aerr := s.getChallenge(ctx, challengeToken)
	if aerr != nil {
		return "", "", aerr
	}
	if ch.Kind != challengeBind {
		return "", "", shared.Err2FAChallengeInvalid
	}
	var user models.AdminUser
	if err := s.users.FirstByID(ctx, ch.UserID, &user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", shared.Err2FAChallengeInvalid
		}
		return "", "", shared.Internal(err)
	}
	if user.Status != models.AdminStatusEnabled {
		return "", "", shared.ErrAccountDisabled
	}
	var existing models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", user.ID).First(&existing).Error; err == nil && existing.ActivatedAt > 0 {
		s.consumeChallenge(ctx, challengeToken)
		return "", "", shared.Err2FAChallengeInvalid
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", shared.Internal(err)
	}
	secret, err := generateTOTPSecret()
	if err != nil {
		return "", "", shared.Internal(err)
	}
	enc, err := s.encryptSecret(secret)
	if err != nil {
		return "", "", shared.Internal(err)
	}
	if aerr := s.upsertPendingTOTP(ctx, user.ID, enc); aerr != nil {
		return "", "", aerr
	}
	return secret, buildOTPAuthURL("Axon", user.Username, secret), nil
}

// BindActivate 登录内强制绑定第二步:校验动态码激活、签发会话并返回一次性恢复码。
func (s *Service) BindActivate(ctx context.Context, challengeToken, code string, rememberDevice bool, ip, userAgent, currentDeviceToken string) (*LoginResult, string, *axonhttp.Error) {
	if s.demoProtected() {
		return nil, "", shared.BadRequest("演示环境禁止绑定两步验证")
	}
	ch, aerr := s.getChallenge(ctx, challengeToken)
	if aerr != nil {
		return nil, "", aerr
	}
	if ch.Kind != challengeBind {
		return nil, "", shared.Err2FAChallengeInvalid
	}
	var user models.AdminUser
	if err := s.users.FirstByID(ctx, ch.UserID, &user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", shared.Err2FAChallengeInvalid
		}
		return nil, "", shared.Internal(err)
	}
	if user.Status != models.AdminStatusEnabled {
		return nil, "", shared.ErrAccountDisabled
	}
	var row models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", user.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", shared.BadRequest("请先获取绑定二维码")
		}
		return nil, "", shared.Internal(err)
	}
	if row.ActivatedAt > 0 {
		s.consumeChallenge(ctx, challengeToken)
		return nil, "", shared.Err2FAChallengeInvalid
	}
	secret, err := s.decryptSecret(row.SecretEnc)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	if !verifyTOTP(secret, code, time.Now()) {
		if s.recordChallengeFailure(ctx, challengeToken, ch) {
			return nil, "", shared.Err2FACodeInvalid
		}
		return nil, "", shared.Err2FAChallengeInvalid
	}
	if err := s.users.DB().WithContext(ctx).Model(&models.AdminUserTotp{}).
		Where("user_id = ?", user.ID).Update("activated_at", time.Now().Unix()).Error; err != nil {
		return nil, "", shared.Internal(err)
	}
	codes, aerr := s.replaceRecoveryCodes(ctx, user.ID)
	if aerr != nil {
		return nil, "", aerr
	}
	s.consumeChallenge(ctx, challengeToken)
	security, serr := s.sys.Security(ctx)
	if serr != nil {
		return nil, "", shared.Internal(serr)
	}
	res, deviceToken, ferr := s.finishLogin(ctx, user, security, rememberDevice, ip, userAgent, currentDeviceToken)
	if ferr != nil {
		return nil, "", ferr
	}
	res.RecoveryCodes = codes
	return res, deviceToken, nil
}
