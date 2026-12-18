// Package email 实现邮件渠道、模版、渲染预览、测试发送与发送日志。
package email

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

// ChannelList 返回全部邮件渠道。
func (s *Service) ChannelList(ctx context.Context, identity *support.Identity) ([]ChannelItem, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.EmailChannel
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
	row, aerr := s.normalizeChannel(ctx, in, nil)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureChannelNameUnique(ctx, row.Name, 0); aerr != nil {
		return nil, aerr
	}
	if row.IsDefault == models.AdminStatusEnabled && row.Status != models.AdminStatusEnabled {
		return nil, shared.BadRequest("已停用渠道不能设为默认渠道")
	}
	row.Password = ""
	if in.Provider != "mock" {
		plain := in.Password
		if row.Port == 0 {
			row.Port = 465
		}
		if row.Username != "" && strings.TrimSpace(plain) == "" {
			return nil, shared.BadRequest("请输入邮箱密码/授权码")
		}
		if strings.TrimSpace(plain) != "" {
			enc, err := s.app.Cipher().Encrypt(plain)
			if err != nil {
				return nil, shared.Internal(err)
			}
			row.Password = enc
		}
	}
	err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row.IsDefault == models.AdminStatusEnabled {
			if err := tx.Model(&models.EmailChannel{}).Where("is_default = ?", models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
				return err
			}
		} else if row.Status == models.AdminStatusEnabled {
			var defCount int64
			if err := tx.Model(&models.EmailChannel{}).Where("is_default = ? AND status = ?", models.AdminStatusEnabled, models.AdminStatusEnabled).Count(&defCount).Error; err != nil {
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

// ChannelUpdate 更新渠道(password 留空保留原值)。
func (s *Service) ChannelUpdate(ctx context.Context, identity *support.Identity, in ChannelInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少渠道 ID")
	}
	var existing models.EmailChannel
	if err := s.channels.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	row, aerr := s.normalizeChannel(ctx, in, &existing)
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
		row.Password = ""
	} else if strings.TrimSpace(in.Password) != "" {
		enc, err := s.app.Cipher().Encrypt(in.Password)
		if err != nil {
			return nil, shared.Internal(err)
		}
		row.Password = enc
	} else {
		row.Password = existing.Password
	}
	if row.Provider == "smtp" && row.Username != "" && row.Password == "" {
		return nil, shared.BadRequest("请输入邮箱密码/授权码")
	}
	err := s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if row.IsDefault == models.AdminStatusEnabled {
			if err := tx.Model(&models.EmailChannel{}).Where("id <> ? AND is_default = ?", existing.ID, models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
				return err
			}
		}
		existing.Name = row.Name
		existing.Provider = row.Provider
		existing.Host = row.Host
		existing.Port = row.Port
		existing.Username = row.Username
		existing.Password = row.Password
		existing.Encryption = row.Encryption
		existing.FromName = row.FromName
		existing.FromEmail = row.FromEmail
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

// ChannelDelete 删除渠道(默认渠道自动提升下一启用渠道)。
func (s *Service) ChannelDelete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.EmailChannel
	if err := s.channels.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if existing.IsDefault == models.AdminStatusEnabled {
		var next models.EmailChannel
		err := s.channels.DB().WithContext(ctx).Where("id <> ? AND status = ?", existing.ID, models.AdminStatusEnabled).Order("id ASC").First(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.BadRequest("默认渠道不可删除,至少保留一个启用渠道")
		}
		if err != nil {
			return shared.Internal(err)
		}
		err = s.channels.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.EmailChannel{}).Where("id = ?", next.ID).Update("is_default", models.AdminStatusEnabled).Error; err != nil {
				return err
			}
			return tx.Delete(&existing).Error
		})
		if err != nil {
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
	var existing models.EmailChannel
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
		if err := tx.Model(&models.EmailChannel{}).Where("is_default = ?", models.AdminStatusEnabled).Update("is_default", models.AdminStatusDisabled).Error; err != nil {
			return err
		}
		return tx.Model(&models.EmailChannel{}).Where("id = ?", id).Update("is_default", models.AdminStatusEnabled).Error
	}); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func (s *Service) normalizeChannel(ctx context.Context, in ChannelInput, existing *models.EmailChannel) (models.EmailChannel, *axonhttp.Error) {
	row := models.EmailChannel{}
	if existing != nil {
		row = *existing
	}
	row.Name = strings.TrimSpace(in.Name)
	if row.Name == "" || utf8.RuneCountInString(row.Name) > 64 {
		return row, shared.BadRequest("渠道名称必填且不超过 64 个字符")
	}
	row.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	if row.Provider == "" {
		row.Provider = "smtp"
	}
	if row.Provider != "smtp" && row.Provider != "mock" {
		return row, shared.BadRequest("不支持的邮件渠道")
	}
	row.FromName = strings.TrimSpace(in.FromName)
	row.FromEmail = strings.TrimSpace(in.FromEmail)
	if utf8.RuneCountInString(row.FromName) > 128 {
		return row, shared.BadRequest("发件人名称不能超过 128 个字符")
	}
	if row.FromEmail == "" || utf8.RuneCountInString(row.FromEmail) > 255 || !emailRe.MatchString(row.FromEmail) {
		return row, shared.BadRequest("请输入正确的发件人邮箱")
	}
	row.Encryption = strings.ToLower(strings.TrimSpace(in.Encryption))
	if row.Provider == "mock" {
		row.Host = ""
		row.Port = 0
		row.Username = ""
		row.Encryption = "none"
	} else {
		row.Host = strings.TrimSpace(in.Host)
		if row.Host == "" || utf8.RuneCountInString(row.Host) > 255 {
			return row, shared.BadRequest("请输入 SMTP 服务器地址")
		}
		row.Port = in.Port
		if row.Port == 0 {
			row.Port = 465
		}
		if row.Port < 1 || row.Port > 65535 {
			return row, shared.BadRequest("端口范围为 1-65535")
		}
		row.Username = strings.TrimSpace(in.Username)
		if utf8.RuneCountInString(row.Username) > 255 {
			return row, shared.BadRequest("用户名不能超过 255 个字符")
		}
		if row.Encryption == "" {
			row.Encryption = "ssl"
		}
		if row.Encryption != "ssl" && row.Encryption != "tls" && row.Encryption != "none" {
			return row, shared.BadRequest("加密方式只能是 ssl/tls/none")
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
	q := s.channels.DB().WithContext(ctx).Model(&models.EmailChannel{}).Where("name = ?", name)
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

func channelItem(m *models.EmailChannel) ChannelItem {
	pwd := ""
	if m.Password != "" {
		pwd = maskedSecret
	}
	return ChannelItem{
		ID:           strconv.FormatUint(m.ID, 10),
		Name:         m.Name,
		Provider:     m.Provider,
		ProviderName: providerName(m.Provider),
		Host:         m.Host,
		Port:         m.Port,
		Username:     m.Username,
		Password:     pwd,
		Encryption:   m.Encryption,
		FromName:     m.FromName,
		FromEmail:    m.FromEmail,
		IsDefault:    m.IsDefault,
		Status:       m.Status,
		Remark:       m.Remark,
		CreatedAt:    m.CreatedAt.Unix(),
		UpdatedAt:    m.UpdatedAt.Unix(),
	}
}
