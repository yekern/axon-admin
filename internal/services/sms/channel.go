// Package sms 实现短信渠道、模版、测试发送与发送日志。
package sms

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/response"
)

// ChannelList 返回全部短信渠道。
func (s *Service) ChannelList(ctx context.Context, identity *support.Identity) ([]ChannelItem, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.SmsChannel
	if err := s.channels.DB().WithContext(ctx).Order("is_default DESC, id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]ChannelItem, 0, len(rows))
	for i := range rows {
		out = append(out, channelItem(&rows[i]))
	}
	return out, nil
}

// ChannelCreate 新增渠道。
func (s *Service) ChannelCreate(ctx context.Context, identity *support.Identity, in ChannelInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := s.normalizeChannel(in, nil)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureChannelNameUnique(ctx, row.Name, 0); aerr != nil {
		return nil, aerr
	}
	if row.IsDefault == models.AdminStatusEnabled && row.Status != models.AdminStatusEnabled {
		return nil, shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	row.SecretKey = ""
	if row.Provider != "mock" {
		if strings.TrimSpace(in.SecretKey) == "" {
			return nil, shared.BadRequest("请输入 SecretKey")
		}
		enc, err := s.app.Cipher().Encrypt(in.SecretKey)
		if err != nil {
			return nil, shared.Internal(err)
		}
		row.SecretKey = enc
	}
	err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row.IsDefault == models.AdminStatusEnabled {
			if err := tx.Model(&models.SmsChannel{}).Where("is_default = ?", models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
				return err
			}
		} else if row.Status == models.AdminStatusEnabled {
			var defCount int64
			if err := tx.Model(&models.SmsChannel{}).Where("is_default = ? AND status = ?", models.AdminStatusEnabled, models.AdminStatusEnabled).Count(&defCount).Error; err != nil {
				return err
			}
			if defCount == 0 {
				row.IsDefault = models.AdminStatusEnabled
			}
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// ChannelUpdate 更新渠道(secret_key 留空保留原值)。
func (s *Service) ChannelUpdate(ctx context.Context, identity *support.Identity, in ChannelInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少渠道 ID")
	}
	var existing models.SmsChannel
	if err := s.channels.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	row, aerr := s.normalizeChannel(in, &existing)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureChannelNameUnique(ctx, row.Name, existing.ID); aerr != nil {
		return nil, aerr
	}
	if existing.IsDefault == models.AdminStatusEnabled {
		if row.Status != models.AdminStatusEnabled {
			return nil, shared.BadRequest("默认渠道不可停用,请先切换默认渠道")
		}
		if row.IsDefault != models.AdminStatusEnabled {
			return nil, shared.BadRequest("默认渠道不可取消,请将其他启用的渠道设为默认渠道")
		}
	}
	if row.IsDefault == models.AdminStatusEnabled && row.Status != models.AdminStatusEnabled {
		return nil, shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	if row.Provider == "mock" {
		row.SecretKey = ""
	} else if strings.TrimSpace(in.SecretKey) != "" {
		enc, err := s.app.Cipher().Encrypt(in.SecretKey)
		if err != nil {
			return nil, shared.Internal(err)
		}
		row.SecretKey = enc
	} else {
		row.SecretKey = existing.SecretKey
	}
	if row.Provider != "mock" && row.SecretKey == "" {
		return nil, shared.BadRequest("请输入 SecretKey")
	}
	err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row.IsDefault == models.AdminStatusEnabled {
			if err := tx.Model(&models.SmsChannel{}).Where("id <> ? AND is_default = ?", existing.ID, models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
				return err
			}
		}
		existing.Name = row.Name
		existing.Provider = row.Provider
		existing.AppId = row.AppId
		existing.AccessKey = row.AccessKey
		existing.SecretKey = row.SecretKey
		existing.SignName = row.SignName
		existing.IsDefault = row.IsDefault
		existing.Status = row.Status
		existing.Remark = row.Remark
		return tx.Save(&existing).Error
	})
	if err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// ChannelDelete 删除渠道(有模版引用时拒绝,默认渠道自动提升下一启用渠道)。
func (s *Service) ChannelDelete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.SmsChannel
	if err := s.channels.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	var tplCount int64
	if err := s.templates.DB().WithContext(ctx).Model(&models.SmsTemplate{}).Where("channel_id = ?", id).Count(&tplCount).Error; err != nil {
		return shared.Internal(err)
	}
	if tplCount > 0 {
		return shared.BadRequest("该渠道下存在短信模版,无法删除")
	}
	if existing.IsDefault == models.AdminStatusEnabled {
		var next models.SmsChannel
		err := s.channels.DB().WithContext(ctx).Where("id <> ? AND status = ?", existing.ID, models.AdminStatusEnabled).Order("id ASC").First(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.BadRequest("默认渠道不可删除,至少保留一个启用渠道")
		}
		if err != nil {
			return shared.Internal(err)
		}
		if err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.SmsChannel{}).Where("id = ?", next.ID).Update("is_default", models.AdminStatusEnabled).Error; err != nil {
				return err
			}
			return tx.Delete(&existing).Error
		}); err != nil {
			return shared.Internal(err)
		}
		return nil
	}
	if err := s.channels.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// ChannelSetDefault 设为默认渠道。
func (s *Service) ChannelSetDefault(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.SmsChannel
	if err := s.channels.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if existing.Status != models.AdminStatusEnabled {
		return shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	if err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.SmsChannel{}).Where("is_default = ?", models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
			return err
		}
		return tx.Model(&models.SmsChannel{}).Where("id = ?", id).Update("is_default", models.AdminStatusEnabled).Error
	}); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func (s *Service) normalizeChannel(in ChannelInput, existing *models.SmsChannel) (models.SmsChannel, *axonhttp.Error) {
	row := models.SmsChannel{}
	if existing != nil {
		row = *existing
	}
	row.Name = strings.TrimSpace(in.Name)
	if row.Name == "" || utf8.RuneCountInString(row.Name) > 64 {
		return row, shared.BadRequest("渠道名称必填且不超过 64 个字符")
	}
	row.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	if row.Provider == "" {
		row.Provider = "aliyun"
	}
	if row.Provider != "aliyun" && row.Provider != "tencent" && row.Provider != "mock" {
		return row, shared.BadRequest("不支持的短信渠道")
	}
	if row.Provider == "mock" {
		row.AppId = ""
		row.AccessKey = ""
		row.SignName = ""
	} else {
		row.AppId = strings.TrimSpace(in.AppId)
		row.AccessKey = strings.TrimSpace(in.AccessKey)
		row.SignName = strings.TrimSpace(in.SignName)
		if row.AccessKey == "" || utf8.RuneCountInString(row.AccessKey) > 255 {
			return row, shared.BadRequest("请输入 AccessKey")
		}
		if row.SignName == "" || utf8.RuneCountInString(row.SignName) > 64 {
			return row, shared.BadRequest("请输入短信签名")
		}
		if row.Provider == "tencent" && strings.TrimSpace(row.AppId) == "" {
			return row, shared.BadRequest("腾讯云短信需填写 AppID")
		}
		if utf8.RuneCountInString(row.AppId) > 64 {
			return row, shared.BadRequest("AppID 不能超过 64 个字符")
		}
	}
	row.Status = strings.ToUpper(strings.TrimSpace(in.Status))
	if row.Status == "" {
		row.Status = models.AdminStatusEnabled
	}
	if row.Status != models.AdminStatusEnabled && row.Status != models.AdminStatusDisabled {
		return row, shared.BadRequest("状态取值无效")
	}
	row.IsDefault = strings.ToUpper(strings.TrimSpace(in.IsDefault))
	if row.IsDefault == "" {
		if existing != nil && existing.IsDefault != "" {
			row.IsDefault = existing.IsDefault
		} else {
			row.IsDefault = models.AdminStatusDisabled
		}
	}
	if row.IsDefault != models.AdminStatusEnabled && row.IsDefault != models.AdminStatusDisabled {
		return row, shared.BadRequest("默认渠道取值无效")
	}
	row.Remark = strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(row.Remark) > 255 {
		return row, shared.BadRequest("备注不能超过 255 个字符")
	}
	return row, nil
}

func (s *Service) ensureChannelNameUnique(ctx context.Context, name string, excludeID uint64) *axonhttp.Error {
	q := s.channels.DB().WithContext(ctx).Model(&models.SmsChannel{}).Where("name = ?", name)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("渠道名称已存在")
	}
	return nil
}

func channelItem(m *models.SmsChannel) ChannelItem {
	sec := ""
	if m.SecretKey != "" {
		sec = maskedSecret
	}
	return ChannelItem{
		ID: strconv.FormatUint(m.ID, 10), Name: m.Name, Provider: m.Provider, ProviderName: providerName(m.Provider),
		AppId: m.AppId, AccessKey: m.AccessKey, SecretKey: sec, SignName: m.SignName,
		IsDefault: m.IsDefault, Status: m.Status, Remark: m.Remark,
		CreatedAt: m.CreatedAt.Unix(), UpdatedAt: m.UpdatedAt.Unix(),
	}
}
