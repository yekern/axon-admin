package auth

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon/crypt"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// TwoFAStatus 返回当前账号两步验证状态。
func (s *Service) TwoFAStatus(ctx context.Context, identity *support.Identity) (*TwoFAStatusResult, *axonhttp.Error) {
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	var row models.AdminUserTotp
	err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).First(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, shared.Internal(err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &TwoFAStatusResult{}, nil
	}
	if row.ActivatedAt <= 0 {
		return &TwoFAStatusResult{Pending: true}, nil
	}
	left, cerr := s.recoveryCodesLeft(ctx, access.User.ID)
	if cerr != nil {
		return nil, shared.Internal(cerr)
	}
	return &TwoFAStatusResult{Enabled: true, BoundAt: row.ActivatedAt, RecoveryCodesLeft: left}, nil
}

// Setup2FA 个人中心绑定第一步:密码确认后生成待激活密钥。
func (s *Service) Setup2FA(ctx context.Context, identity *support.Identity, password string) (string, string, *axonhttp.Error) {
	if s.demoProtected() {
		return "", "", shared.BadRequest("演示环境禁止修改两步验证")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return "", "", aerr
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return "", "", shared.BadRequest("密码错误")
	}
	security, serr := s.sys.Security(ctx)
	if serr != nil {
		return "", "", shared.Internal(serr)
	}
	if !security.TotpEnabled {
		return "", "", shared.BadRequest("管理员未开启两步验证")
	}
	var existing models.AdminUserTotp
	err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).First(&existing).Error
	if err == nil && existing.ActivatedAt > 0 {
		return "", "", shared.BadRequest("两步验证已开启，请先关闭")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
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
	if aerr := s.upsertPendingTOTP(ctx, access.User.ID, enc); aerr != nil {
		return "", "", aerr
	}
	return secret, buildOTPAuthURL("Axon", access.User.Username, secret), nil
}

// Activate2FA 个人中心绑定第二步:校验动态码激活并返回一次性恢复码。
func (s *Service) Activate2FA(ctx context.Context, identity *support.Identity, password, code string) ([]string, *axonhttp.Error) {
	if s.demoProtected() {
		return nil, shared.BadRequest("演示环境禁止修改两步验证")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return nil, shared.BadRequest("密码错误")
	}
	security, serr := s.sys.Security(ctx)
	if serr != nil {
		return nil, shared.Internal(serr)
	}
	if !security.TotpEnabled {
		return nil, shared.BadRequest("管理员未开启两步验证")
	}
	var row models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.BadRequest("请先获取绑定二维码")
		}
		return nil, shared.Internal(err)
	}
	if row.ActivatedAt > 0 {
		return nil, shared.BadRequest("两步验证已开启")
	}
	secret, err := s.decryptSecret(row.SecretEnc)
	if err != nil {
		return nil, shared.Internal(err)
	}
	if !verifyTOTP(secret, code, time.Now()) {
		return nil, shared.Err2FACodeInvalid
	}
	if err := s.users.DB().WithContext(ctx).Model(&models.AdminUserTotp{}).
		Where("user_id = ?", access.User.ID).Update("activated_at", time.Now().Unix()).Error; err != nil {
		return nil, shared.Internal(err)
	}
	return s.replaceRecoveryCodes(ctx, access.User.ID)
}

// Disable2FA 关闭两步验证并吊销当前账号全部会话。
func (s *Service) Disable2FA(ctx context.Context, identity *support.Identity, password, code string) *axonhttp.Error {
	if s.demoProtected() {
		return shared.BadRequest("演示环境禁止修改两步验证")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return aerr
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return shared.BadRequest("密码错误")
	}
	var row models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.BadRequest("两步验证未开启")
		}
		return shared.Internal(err)
	}
	if row.ActivatedAt <= 0 {
		return shared.BadRequest("两步验证未开启")
	}
	ok, verr := s.verifySecondFactorCode(ctx, access.User.ID, code, true)
	if verr != nil {
		return verr
	}
	if !ok {
		return shared.Err2FACodeInvalid
	}
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", access.User.ID).Delete(&models.AdminUserTotp{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("user_id = ?", access.User.ID).Delete(&models.AdminUserTotpRecovery{}).Error
	}); err != nil {
		return shared.Internal(err)
	}
	uidStr := strconv.FormatUint(access.User.ID, 10)
	if mgr := s.manager(); mgr != nil {
		_ = mgr.RevokeAll(uidStr)
	}
	rbac.ClearSession(ctx, s.app.Cache(), uidStr)
	return nil
}

// RegenerateRecoveryCodes 重新生成恢复码(旧码整体作废)。
func (s *Service) RegenerateRecoveryCodes(ctx context.Context, identity *support.Identity, password, code string) ([]string, *axonhttp.Error) {
	if s.demoProtected() {
		return nil, shared.BadRequest("演示环境禁止修改两步验证")
	}
	access, aerr := rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	if !crypt.VerifyPassword(password, access.User.PasswordHash) {
		return nil, shared.BadRequest("密码错误")
	}
	var row models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", access.User.ID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, shared.BadRequest("两步验证未开启")
		}
		return nil, shared.Internal(err)
	}
	if row.ActivatedAt <= 0 {
		return nil, shared.BadRequest("两步验证未开启")
	}
	ok, verr := s.verifySecondFactorCode(ctx, access.User.ID, code, true)
	if verr != nil {
		return nil, verr
	}
	if !ok {
		return nil, shared.Err2FACodeInvalid
	}
	return s.replaceRecoveryCodes(ctx, access.User.ID)
}

func (s *Service) verifySecondFactorCode(ctx context.Context, userID uint64, code string, allowRecovery bool) (bool, *axonhttp.Error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return false, nil
	}
	var row models.AdminUserTotp
	if err := s.users.DB().WithContext(ctx).Where("user_id = ?", userID).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, shared.Internal(err)
	}
	if row.ActivatedAt <= 0 {
		return false, nil
	}
	if isSixDigits(code) {
		secret, err := s.decryptSecret(row.SecretEnc)
		if err != nil {
			return false, shared.Internal(err)
		}
		if verifyTOTP(secret, code, time.Now()) {
			return true, nil
		}
	}
	if !allowRecovery {
		return false, nil
	}
	norm := normalizeRecoveryCode(code)
	if len(norm) < 8 {
		return false, nil
	}
	hash := sha256Hex(norm)
	var rec models.AdminUserTotpRecovery
	err := s.users.DB().WithContext(ctx).Where("user_id = ? AND code_hash = ?", userID, hash).First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, shared.Internal(err)
	}
	if err := s.users.DB().WithContext(ctx).Unscoped().Delete(&rec).Error; err != nil {
		return false, shared.Internal(err)
	}
	return true, nil
}

func (s *Service) upsertPendingTOTP(ctx context.Context, userID uint64, secretEnc string) *axonhttp.Error {
	var row models.AdminUserTotp
	err := s.users.DB().WithContext(ctx).Where("user_id = ?", userID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = models.AdminUserTotp{UserId: userID, SecretEnc: secretEnc, ActivatedAt: 0}
		if cerr := s.users.DB().WithContext(ctx).Create(&row).Error; cerr != nil {
			return shared.Internal(cerr)
		}
		return nil
	}
	if err != nil {
		return shared.Internal(err)
	}
	if uerr := s.users.DB().WithContext(ctx).Model(&models.AdminUserTotp{}).Where("user_id = ?", userID).
		Updates(map[string]any{"secret_enc": secretEnc, "activated_at": 0}).Error; uerr != nil {
		return shared.Internal(uerr)
	}
	return nil
}

func (s *Service) replaceRecoveryCodes(ctx context.Context, userID uint64) ([]string, *axonhttp.Error) {
	plain, hashes, err := generateRecoveryCodes()
	if err != nil {
		return nil, shared.Internal(err)
	}
	if err := s.users.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("user_id = ?", userID).Delete(&models.AdminUserTotpRecovery{}).Error; err != nil {
			return err
		}
		rows := make([]models.AdminUserTotpRecovery, 0, len(hashes))
		for _, h := range hashes {
			rows = append(rows, models.AdminUserTotpRecovery{UserId: userID, CodeHash: h})
		}
		return tx.Create(&rows).Error
	}); err != nil {
		return nil, shared.Internal(err)
	}
	return plain, nil
}

func (s *Service) recoveryCodesLeft(ctx context.Context, userID uint64) (int64, error) {
	var n int64
	err := s.users.DB().WithContext(ctx).Model(&models.AdminUserTotpRecovery{}).Where("user_id = ?", userID).Count(&n).Error
	return n, err
}

func (s *Service) encryptSecret(plain string) (string, error) {
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("admin auth: cipher unavailable")
	}
	return s.app.Cipher().Encrypt(plain)
}

func (s *Service) decryptSecret(enc string) (string, error) {
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("admin auth: cipher unavailable")
	}
	return s.app.Cipher().Decrypt(enc)
}
