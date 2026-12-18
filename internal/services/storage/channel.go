// Package storage 管理存储渠道(local/qiniu/oss/cos/minio):凭据加密、默认渠道与动态存储驱动。
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/response"
)

// Create 新增存储渠道。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	normalized, secretPlain, aerr := s.normalizeInput(in, nil, true)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, normalized.Name, 0); aerr != nil {
		return nil, aerr
	}
	if normalized.IsDefault == "Y" && normalized.Status != "Y" {
		return nil, shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	enc, err := s.encryptSecret(secretPlain)
	if err != nil {
		return nil, shared.Internal(err)
	}
	row := models.SysStorageChannel{
		Name:          normalized.Name,
		Driver:        normalized.Driver,
		BaseURL:       normalized.BaseURL,
		Endpoint:      normalized.Endpoint,
		Region:        normalized.Region,
		AccessKey:     normalized.AccessKey,
		SecretKey:     enc,
		Bucket:        normalized.Bucket,
		PrivateBucket: normalized.PrivateBucket,
		IsDefault:     normalized.IsDefault,
		Status:        normalized.Status,
		Remark:        normalized.Remark,
	}
	if err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row.IsDefault == "Y" {
			if err := tx.Model(&models.SysStorageChannel{}).Where("deleted_at IS NULL AND is_default = ?", "Y").
				Update("is_default", "N").Error; err != nil {
				return err
			}
		} else if row.Status == "Y" {
			var defaults int64
			if err := tx.Model(&models.SysStorageChannel{}).Where("deleted_at IS NULL AND is_default = ? AND status = ?", "Y", "Y").
				Count(&defaults).Error; err != nil {
				return err
			}
			if defaults == 0 {
				row.IsDefault = "Y"
			}
		}
		return tx.Create(&row).Error
	}); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// Update 更新存储渠道(secret_key 留空保留原密文)。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少渠道 ID")
	}
	var existing models.SysStorageChannel
	if err := s.repo.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, secretPlain, aerr := s.normalizeInput(in, &existing, false)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, normalized.Name, existing.ID); aerr != nil {
		return nil, aerr
	}
	if existing.IsDefault == "Y" {
		if normalized.Status != "Y" {
			return nil, shared.BadRequest("默认渠道不可停用，请先切换默认渠道")
		}
		if normalized.IsDefault != "Y" {
			return nil, shared.BadRequest("默认渠道不可取消，请先将其他启用渠道设为默认")
		}
	}
	if normalized.IsDefault == "Y" && normalized.Status != "Y" {
		return nil, shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	secretEnc := existing.SecretKey
	if normalized.Driver == models.StorageDriverLocal {
		secretEnc = ""
	} else if secretPlain != "" {
		enc, err := s.encryptSecret(secretPlain)
		if err != nil {
			return nil, shared.Internal(err)
		}
		secretEnc = enc
	}
	if err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if normalized.IsDefault == "Y" {
			if err := tx.Model(&models.SysStorageChannel{}).
				Where("deleted_at IS NULL AND id <> ? AND is_default = ?", existing.ID, "Y").
				Update("is_default", "N").Error; err != nil {
				return err
			}
		}
		return tx.Model(&models.SysStorageChannel{}).Where("id = ?", existing.ID).Updates(map[string]any{
			"name":           normalized.Name,
			"driver":         normalized.Driver,
			"base_url":       normalized.BaseURL,
			"endpoint":       normalized.Endpoint,
			"region":         normalized.Region,
			"access_key":     normalized.AccessKey,
			"secret_key":     secretEnc,
			"bucket":         normalized.Bucket,
			"private_bucket": normalized.PrivateBucket,
			"is_default":     normalized.IsDefault,
			"status":         normalized.Status,
			"remark":         normalized.Remark,
		}).Error
	}); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 软删渠道;默认渠道会先自动切换至其他启用渠道。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.SysStorageChannel
	if err := s.repo.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	return aerrFromDB(s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if existing.IsDefault == "Y" {
			var next models.SysStorageChannel
			err := tx.Where("deleted_at IS NULL AND id <> ? AND status = ?", existing.ID, "Y").
				Order("id ASC").First(&next).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return shared.BadRequest("默认渠道不可删除，至少保留一个启用渠道")
			}
			if err != nil {
				return err
			}
			if err := tx.Model(&models.SysStorageChannel{}).Where("id = ?", next.ID).
				Update("is_default", "Y").Error; err != nil {
				return err
			}
		}
		return tx.Delete(&existing).Error
	}))
}

func aerrFromDB(err error) *axonhttp.Error {
	if err == nil {
		return nil
	}
	if ae, ok := err.(*axonhttp.Error); ok {
		return ae
	}
	return shared.Internal(err)
}

// SetDefault 切换默认渠道(必须启用)。
func (s *Service) SetDefault(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var ch models.SysStorageChannel
	if err := s.repo.FirstByID(ctx, id, &ch); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if ch.Status != "Y" {
		return shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	if err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.SysStorageChannel{}).
			Where("deleted_at IS NULL AND id <> ? AND is_default = ?", ch.ID, "Y").
			Update("is_default", "N").Error; err != nil {
			return err
		}
		return tx.Model(&models.SysStorageChannel{}).Where("id = ?", ch.ID).
			Update("is_default", "Y").Error
	}); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Test 对渠道执行小对象写/读/删连通性测试。
func (s *Service) Test(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var ch models.SysStorageChannel
	if err := s.repo.FirstByID(ctx, id, &ch); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	disk, err := s.OpenStorage(&ch)
	if err != nil {
		return shared.BadRequest("存储渠道测试失败：" + truncateErr(err.Error()))
	}
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	key := fmt.Sprintf("_connectivity_test/%d.txt", time.Now().UnixNano())
	content := []byte("axon storage channel connectivity test")
	if err := disk.Put(tctx, key, strings.NewReader(string(content)), int64(len(content))); err != nil {
		return shared.BadRequest("存储渠道测试失败：" + truncateErr(err.Error()))
	}
	rc, gerr := disk.Get(tctx, key)
	if gerr != nil {
		_ = disk.Delete(tctx, key)
		return shared.BadRequest("存储渠道测试失败：" + truncateErr(gerr.Error()))
	}
	got, rerr := io.ReadAll(rc)
	_ = rc.Close()
	if rerr != nil || string(got) != string(content) {
		_ = disk.Delete(tctx, key)
		if rerr != nil {
			return shared.BadRequest("存储渠道测试失败：" + truncateErr(rerr.Error()))
		}
		return shared.BadRequest("存储渠道测试失败：读写内容不一致")
	}
	if err := disk.Delete(tctx, key); err != nil {
		return shared.BadRequest("存储渠道测试失败：" + truncateErr(err.Error()))
	}
	return nil
}
