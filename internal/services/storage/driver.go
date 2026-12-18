// Package storage 管理存储渠道(local/qiniu/oss/cos/minio):凭据加密、默认渠道与动态存储驱动。
package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	axconfig "github.com/yekern/axon/config"
	"github.com/yekern/axon/filesystem"

	"axon-admin/internal/models"
)

// DefaultChannel 返回当前默认启用渠道(找不到默认时回退首个启用渠道;无渠道返回 nil,nil)。
func (s *Service) DefaultChannel(ctx context.Context) (*models.SysStorageChannel, error) {
	var ch models.SysStorageChannel
	err := s.repo.DB().WithContext(ctx).
		Where("deleted_at IS NULL AND is_default = ? AND status = ?", "Y", "Y").
		Order("id ASC").First(&ch).Error
	if err == nil {
		return &ch, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	err = s.repo.DB().WithContext(ctx).Where("deleted_at IS NULL AND status = ?", "Y").
		Order("id ASC").First(&ch).Error
	if err == nil {
		return &ch, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return nil, err
}

// ChannelByIDUnscoped 读取渠道(含已软删,用于历史附件访问)。
func (s *Service) ChannelByIDUnscoped(ctx context.Context, id uint64) (*models.SysStorageChannel, error) {
	if id == 0 {
		return nil, nil
	}
	var ch models.SysStorageChannel
	err := s.repo.DB().WithContext(ctx).Unscoped().Where("id = ?", id).First(&ch).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ch, nil
}

// OpenDefaultStorage 打开默认渠道的存储驱动,并返回驱动代码/渠道ID/是否私有 Bucket。
// 无可用渠道时回退应用配置的默认 Axon filesystem(local)。
func (s *Service) OpenDefaultStorage(ctx context.Context) (filesystem.Storage, string, uint64, bool, error) {
	ch, err := s.DefaultChannel(ctx)
	if err != nil {
		return nil, "", 0, false, err
	}
	if ch == nil {
		if s.app == nil || s.app.Filesystem() == nil {
			return nil, "", 0, false, errors.New("storage: filesystem unavailable")
		}
		return s.app.Filesystem().Default(), models.StorageDriverLocal, 0, false, nil
	}
	disk, err := s.OpenStorage(ch)
	if err != nil {
		return nil, "", 0, false, err
	}
	return disk, ch.Driver, ch.ID, ch.PrivateBucket && ch.Driver != models.StorageDriverLocal, nil
}

// OpenStorageByID 按渠道 ID 打开存储驱动(未找到渠道时回退 local)。
func (s *Service) OpenStorageByID(ctx context.Context, channelID uint64) (filesystem.Storage, error) {
	if channelID == 0 {
		if s.app == nil || s.app.Filesystem() == nil {
			return nil, errors.New("storage: filesystem unavailable")
		}
		return s.app.Filesystem().Default(), nil
	}
	ch, err := s.ChannelByIDUnscoped(ctx, channelID)
	if err != nil {
		return nil, err
	}
	if ch == nil {
		if s.app == nil || s.app.Filesystem() == nil {
			return nil, errors.New("storage: filesystem unavailable")
		}
		return s.app.Filesystem().Default(), nil
	}
	return s.OpenStorage(ch)
}

// OpenStorage 将渠道记录转换为 Axon filesystem.Storage 实例。
func (s *Service) OpenStorage(ch *models.SysStorageChannel) (filesystem.Storage, error) {
	if ch == nil {
		return nil, errors.New("storage: nil channel")
	}
	if ch.Driver == models.StorageDriverLocal {
		if s.app == nil || s.app.Filesystem() == nil {
			return nil, errors.New("storage: filesystem unavailable")
		}
		return s.app.Filesystem().Default(), nil
	}
	secret, err := s.decryptSecret(ch.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("storage: decrypt secret: %w", err)
	}
	diskCfg := axconfig.StorageDisk{
		Endpoint:  strings.TrimSpace(ch.Endpoint),
		Region:    strings.TrimSpace(ch.Region),
		Bucket:    strings.TrimSpace(ch.Bucket),
		AccessKey: strings.TrimSpace(ch.AccessKey),
		SecretKey: secret,
		SecretID:  strings.TrimSpace(ch.AccessKey),
		Domain:    strings.TrimSpace(ch.BaseURL),
	}
	switch ch.Driver {
	case models.StorageDriverQiniu:
		diskCfg.Driver = "kodo"
	case models.StorageDriverOSS:
		diskCfg.Driver = "oss"
		if diskCfg.Endpoint == "" && diskCfg.Region != "" {
			if strings.Contains(diskCfg.Region, ".aliyuncs.com") {
				diskCfg.Endpoint = diskCfg.Region
			} else {
				diskCfg.Endpoint = diskCfg.Region + ".aliyuncs.com"
			}
		}
		diskCfg.UseSSL = true
	case models.StorageDriverCOS:
		diskCfg.Driver = "cos"
		diskCfg.UseSSL = true
	case models.StorageDriverMinio:
		diskCfg.Driver = "s3"
		endpoint := diskCfg.Endpoint
		useSSL := false
		lower := strings.ToLower(endpoint)
		if strings.HasPrefix(lower, "https://") {
			useSSL = true
			endpoint = endpoint[len("https://"):]
		} else if strings.HasPrefix(lower, "http://") {
			endpoint = endpoint[len("http://"):]
		}
		diskCfg.Endpoint = strings.TrimRight(endpoint, "/")
		diskCfg.UseSSL = useSSL
		if diskCfg.Region == "" {
			diskCfg.Region = "us-east-1"
		}
	default:
		return nil, fmt.Errorf("storage: unsupported driver %q", ch.Driver)
	}
	cfg := axconfig.StorageConfig{
		Default: "channel",
		Disks:   map[string]axconfig.StorageDisk{"channel": diskCfg},
	}
	fs, err := filesystem.New(cfg, "")
	if err != nil {
		return nil, err
	}
	return fs.Default(), nil
}
