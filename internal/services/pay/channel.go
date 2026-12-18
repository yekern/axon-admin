// Package pay 实现支付渠道配置(微信支付/支付宝/Mock)、密钥加密脱敏与配置自检。
package pay

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	axonhttp "github.com/yekern/axon/http"

	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) buildChannel(ctx context.Context, in SaveInput, existing *models.PayChannel, isCreate bool) (models.PayChannel, *axonhttp.Error) {
	var out models.PayChannel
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
			return out, shared.BadRequest("支付类型创建后不可变更")
		}
		driver = existing.Driver
	} else if driver == "" {
		return out, shared.BadRequest("请选择支付类型")
	}
	if _, ok := driverNames[driver]; !ok {
		return out, shared.BadRequest("不支持的支付类型")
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
	remark := strings.TrimSpace(in.Remark)
	if utf8.RuneCountInString(remark) > 255 {
		return out, shared.BadRequest("备注不能超过 255 个字符")
	}
	if isCreate {
		var count int64
		if err := s.repo.DB().WithContext(ctx).Model(&models.PayChannel{}).Where("driver = ?", driver).Count(&count).Error; err != nil {
			return out, shared.Internal(err)
		}
		if count > 0 {
			return out, shared.BadRequest("该支付类型渠道已存在")
		}
	}
	out = models.PayChannel{Name: name, Driver: driver, Status: status, Remark: remark}
	switch driver {
	case "mock":
		// Mock 渠道无需任何凭据与回调地址。
		return out, nil
	case "wechat":
		appID := strings.TrimSpace(in.AppId)
		if appID == "" {
			return out, shared.BadRequest("请输入公众号/小程序 AppID")
		}
		mchID := strings.TrimSpace(in.MchId)
		if mchID == "" {
			return out, shared.BadRequest("请输入商户号")
		}
		serial := strings.TrimSpace(in.MerchantSerialNo)
		if serial == "" {
			return out, shared.BadRequest("请输入证书序列号")
		}
		notify := strings.TrimSpace(in.NotifyUrl)
		if notify == "" {
			return out, shared.BadRequest("请输入回调地址")
		}
		if !validHTTPURL(notify) {
			return out, shared.BadRequest("回调地址格式无效")
		}
		if utf8.RuneCountInString(appID) > 128 || utf8.RuneCountInString(mchID) > 128 || utf8.RuneCountInString(serial) > 128 {
			return out, shared.BadRequest("AppID/商户号/证书序列号长度超出限制")
		}
		if utf8.RuneCountInString(notify) > 512 {
			return out, shared.BadRequest("回调地址不能超过 512 个字符")
		}
		apiV3 := strings.TrimSpace(in.ApiV3Key)
		if apiV3 != "" {
			enc, err := s.encrypt(apiV3)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.ApiV3Key = enc
		} else if existing != nil {
			out.ApiV3Key = existing.ApiV3Key
		}
		if out.ApiV3Key == "" {
			return out, shared.BadRequest("请输入 APIv3 密钥")
		}
		priv := strings.TrimSpace(in.MerchantPrivateKey)
		if priv != "" {
			enc, err := s.encrypt(priv)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.MerchantPrivateKey = enc
		} else if existing != nil {
			out.MerchantPrivateKey = existing.MerchantPrivateKey
		}
		if out.MerchantPrivateKey == "" {
			return out, shared.BadRequest("请输入商户 API 私钥")
		}
		out.AppId = appID
		out.MchId = mchID
		out.MerchantSerialNo = serial
		out.NotifyUrl = notify
	case "alipay":
		appID := strings.TrimSpace(in.AppId)
		if appID == "" {
			return out, shared.BadRequest("请输入支付宝应用 AppID")
		}
		notify := strings.TrimSpace(in.NotifyUrl)
		if notify == "" {
			return out, shared.BadRequest("请输入回调地址")
		}
		if !validHTTPURL(notify) {
			return out, shared.BadRequest("回调地址格式无效")
		}
		if utf8.RuneCountInString(appID) > 128 {
			return out, shared.BadRequest("AppID 不能超过 128 个字符")
		}
		if utf8.RuneCountInString(notify) > 512 {
			return out, shared.BadRequest("回调地址不能超过 512 个字符")
		}
		gw := strings.TrimSpace(in.Gateway)
		if gw != "" && !validHTTPURL(gw) {
			return out, shared.BadRequest("网关地址格式无效")
		}
		if utf8.RuneCountInString(gw) > 512 {
			return out, shared.BadRequest("网关地址不能超过 512 个字符")
		}
		appPriv := strings.TrimSpace(in.AppPrivateKey)
		if appPriv != "" {
			enc, err := s.encrypt(appPriv)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.AppPrivateKey = enc
		} else if existing != nil {
			out.AppPrivateKey = existing.AppPrivateKey
		}
		if out.AppPrivateKey == "" {
			return out, shared.BadRequest("请输入应用私钥")
		}
		pubKey := strings.TrimSpace(in.AlipayPublicKey)
		if pubKey != "" {
			enc, err := s.encrypt(pubKey)
			if err != nil {
				return out, shared.Internal(err)
			}
			out.AlipayPublicKey = enc
		} else if existing != nil {
			out.AlipayPublicKey = existing.AlipayPublicKey
		}
		if out.AlipayPublicKey == "" {
			return out, shared.BadRequest("请输入支付宝公钥")
		}
		out.AppId = appID
		out.Gateway = gw
		out.NotifyUrl = notify
	}
	return out, nil
}

func (s *Service) encrypt(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("pay: cipher unavailable")
	}
	return s.app.Cipher().Encrypt(plain)
}

func (s *Service) decrypt(enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	if s.app == nil || s.app.Cipher() == nil {
		return "", errors.New("pay: cipher unavailable")
	}
	return s.app.Cipher().Decrypt(enc)
}
