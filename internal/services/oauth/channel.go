// Package oauth 实现三方登录渠道配置(微信/支付宝)、密钥加密脱敏与配置自检。
package oauth

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) buildChannel(ctx context.Context, in SaveInput, existing *models.OauthChannel, isCreate bool) (models.OauthChannel, *axonhttp.Error) {
	var out models.OauthChannel
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return out, shared.BadRequest("请输入渠道名称")
	}
	if utf8.RuneCountInString(name) > 64 {
		return out, shared.BadRequest("渠道名称不能超过 64 个字符")
	}
	driver := strings.ToLower(strings.TrimSpace(in.Driver))
	if !isCreate {
		if driver != "" && driver != existing.Driver {
			return out, shared.BadRequest("登录平台创建后不可变更")
		}
		driver = existing.Driver
	} else if driver == "" {
		return out, shared.BadRequest("请选择登录平台")
	}
	if _, ok := driverNames[driver]; !ok {
		return out, shared.BadRequest("不支持的登录平台")
	}
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		if existing != nil && existing.Status != "" {
			status = existing.Status
		} else {
			status = models.AdminStatusEnabled
		}
	}
	if status != models.AdminStatusEnabled && status != models.AdminStatusDisabled {
		return out, shared.BadRequest("状态取值无效(应为 Y/N)")
	}
	appID := strings.TrimSpace(in.AppId)
	if utf8.RuneCountInString(appID) > 128 {
		return out, shared.BadRequest("AppID 不能超过 128 个字符")
	}
	remark := strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(remark) > 255 {
		return out, shared.BadRequest("备注不能超过 255 个字符")
	}
	if isCreate {
		var count int64
		if err := s.repo.DB().WithContext(ctx).Model(&models.OauthChannel{}).Where("driver = ?", driver).Count(&count).Error; err != nil {
			return out, shared.Internal(err)
		}
		if count > 0 {
			return out, shared.BadRequest("该登录平台渠道已存在")
		}
	}
	// 密钥字段上限保护(明文长度)。
	if utf8.RuneCountInString(in.AppSecret) > 4096 {
		return out, shared.BadRequest("AppSecret 长度超出限制")
	}
	if utf8.RuneCountInString(in.PrivateKey) > 16384 {
		return out, shared.BadRequest("应用私钥长度超出限制")
	}
	if utf8.RuneCountInString(in.ExtraJson) > 4096 {
		return out, shared.BadRequest("extra_json 长度超出限制")
	}
	out = models.OauthChannel{
		Name:   name,
		Driver: driver,
		Status: status,
		AppId:  appID,
		Remark: remark,
	}
	switch driver {
	case "wechat":
		secret := strings.TrimSpace(in.AppSecret)
		if secret != "" {
			enc, err := s.encrypt(secret)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.AppSecret = enc
		} else if existing != nil {
			out.AppSecret = existing.AppSecret
		}
		// 清理支付宝专属字段。
		out.PrivateKey = ""
		out.ExtraJson = ""
	case "alipay":
		priv := strings.TrimSpace(in.PrivateKey)
		if priv != "" {
			enc, err := s.encrypt(priv)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.PrivateKey = enc
		} else if existing != nil {
			out.PrivateKey = existing.PrivateKey
		}
		out.AppSecret = ""
		existingExtra := ""
		if existing != nil {
			existingExtra = existing.ExtraJson
		}
		merged, aerr := s.mergeExtraJSON(existingExtra, in.ExtraJson)
		if aerr != nil {
			return out, aerr
		}
		out.ExtraJson = merged
	}
	return out, nil
}

func (s *Service) encrypt(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("oauth: cipher unavailable")
	}
	return s.app.Cipher().Encrypt(plain)
}

func (s *Service) decrypt(enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("oauth: cipher unavailable")
	}
	return s.app.Cipher().Decrypt(enc)
}
