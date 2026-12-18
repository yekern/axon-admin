// Package storage 管理存储渠道(local/qiniu/oss/cos/minio):凭据加密、默认渠道与动态存储驱动。
package storage

import (
	"context"
	"errors"
	"strconv"
	"unicode/utf8"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// Service 负责存储渠道 CRUD、默认渠道切换与 Axon Filesystem 驱动实例化。
type Service struct {
	app  *axon.Application
	repo *repositories.SysStorageChannelRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:  app,
		repo: repositories.NewSysStorageChannelRepository(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.repo.DB(), s.app.Cache(), identity)
}

// List 返回有效存储渠道(默认渠道优先)。
func (s *Service) List(ctx context.Context, identity *support.Identity) ([]Item, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.SysStorageChannel
	if err := s.repo.DB().WithContext(ctx).Where("deleted_at IS NULL").
		Order("is_default DESC, id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]Item, 0, len(rows))
	for i := range rows {
		out = append(out, itemFromModel(&rows[i]))
	}
	return out, nil
}

func itemFromModel(row *models.SysStorageChannel) Item {
	secret := ""
	if row.SecretKey != "" {
		secret = maskedSecret
	}
	return Item{
		ID:            strconv.FormatUint(row.ID, 10),
		Name:          row.Name,
		Driver:        row.Driver,
		DriverName:    driverName(row.Driver),
		IsDefault:     row.IsDefault,
		Status:        row.Status,
		BaseURL:       row.BaseURL,
		Endpoint:      row.Endpoint,
		Region:        row.Region,
		AccessKey:     row.AccessKey,
		SecretKey:     secret,
		Bucket:        row.Bucket,
		PrivateBucket: row.PrivateBucket,
		Remark:        row.Remark,
		CreatedAt:     row.CreatedAt.Unix(),
		UpdatedAt:     row.UpdatedAt.Unix(),
	}
}

func driverName(driver string) string {
	if v, ok := driverNames[driver]; ok {
		return v
	}
	return driver
}

func (s *Service) encryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("storage: cipher unavailable")
	}
	return s.app.Cipher().Encrypt(plain)
}

func (s *Service) decryptSecret(cipherText string) (string, error) {
	if cipherText == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("storage: cipher unavailable")
	}
	return s.app.Cipher().Decrypt(cipherText)
}

func truncateErr(msg string) string {
	if utf8.RuneCountInString(msg) <= 200 {
		return msg
	}
	r := []rune(msg)
	return string(r[:200]) + "..."
}
