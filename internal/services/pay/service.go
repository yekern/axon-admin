// Package pay 实现支付渠道配置(微信支付/支付宝/Mock)、密钥加密脱敏与配置自检。
package pay

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/response"
)

// Service 负责支付渠道配置。
type Service struct {
	app  *axon.Application
	repo *repositories.PayChannelRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, repo: repositories.NewPayChannelRepository(app)}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.repo.DB(), s.app.Cache(), identity)
}

// List 返回支付渠道列表(各类型独立启停,已脱敏)。
func (s *Service) List(ctx context.Context, identity *support.Identity) ([]ChannelItem, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.PayChannel
	if err := s.repo.DB().WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]ChannelItem, 0, len(rows))
	for i := range rows {
		out = append(out, s.itemFromModel(&rows[i]))
	}
	return out, nil
}

// Create 新增支付渠道(driver 全局唯一)。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	row, aerr := s.buildChannel(ctx, in, nil, true)
	if aerr != nil {
		return nil, aerr
	}
	if err := s.repo.Create(ctx, &row); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(row.ID, 10)}, nil
}

// Update 更新支付渠道:支付类型不可变更,密钥/私钥留空保持原值。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少渠道 ID")
	}
	var existing models.PayChannel
	if err := s.repo.FirstByID(ctx, strconv.FormatUint(in.ID, 10), &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	built, aerr := s.buildChannel(ctx, in, &existing, false)
	if aerr != nil {
		return nil, aerr
	}
	existing.Name = built.Name
	existing.Status = built.Status
	existing.AppId = built.AppId
	existing.MchId = built.MchId
	existing.ApiV3Key = built.ApiV3Key
	existing.MerchantSerialNo = built.MerchantSerialNo
	existing.MerchantPrivateKey = built.MerchantPrivateKey
	existing.AppPrivateKey = built.AppPrivateKey
	existing.AlipayPublicKey = built.AlipayPublicKey
	existing.Gateway = built.Gateway
	existing.NotifyUrl = built.NotifyUrl
	existing.Remark = built.Remark
	if err := s.repo.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除支付渠道(软删除,释放支付类型)。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var row models.PayChannel
	if err := s.repo.FirstByID(ctx, strconv.FormatUint(id, 10), &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if err := s.repo.Delete(ctx, &row); err != nil {
		return shared.Internal(err)
	}
	return nil
}

// Test 执行配置字段完整性自检(不发起真实支付请求)。
func (s *Service) Test(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var row models.PayChannel
	if err := s.repo.FirstByID(ctx, strconv.FormatUint(id, 10), &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	switch row.Driver {
	case "mock":
		return nil
	case "wechat":
		missing := make([]string, 0, 6)
		if strings.TrimSpace(row.AppId) == "" {
			missing = append(missing, "AppID")
		}
		if strings.TrimSpace(row.MchId) == "" {
			missing = append(missing, "商户号")
		}
		if strings.TrimSpace(row.ApiV3Key) == "" {
			missing = append(missing, "APIv3 密钥")
		} else if _, err := s.decrypt(row.ApiV3Key); err != nil {
			return shared.BadRequest("配置自检失败: APIv3 密钥无法解密")
		}
		if strings.TrimSpace(row.MerchantSerialNo) == "" {
			missing = append(missing, "证书序列号")
		}
		if strings.TrimSpace(row.MerchantPrivateKey) == "" {
			missing = append(missing, "商户 API 私钥")
		} else if _, err := s.decrypt(row.MerchantPrivateKey); err != nil {
			return shared.BadRequest("配置自检失败: 商户 API 私钥无法解密")
		}
		if strings.TrimSpace(row.NotifyUrl) == "" {
			missing = append(missing, "回调地址")
		} else if !validHTTPURL(row.NotifyUrl) {
			return shared.BadRequest("回调地址格式无效")
		}
		if len(missing) > 0 {
			return shared.BadRequest("配置不完整,缺少: " + strings.Join(missing, "、"))
		}
		return nil
	case "alipay":
		missing := make([]string, 0, 4)
		if strings.TrimSpace(row.AppId) == "" {
			missing = append(missing, "AppID")
		}
		if strings.TrimSpace(row.AppPrivateKey) == "" {
			missing = append(missing, "应用私钥")
		} else if _, err := s.decrypt(row.AppPrivateKey); err != nil {
			return shared.BadRequest("配置自检失败: 应用私钥无法解密")
		}
		if strings.TrimSpace(row.AlipayPublicKey) == "" {
			missing = append(missing, "支付宝公钥")
		} else if _, err := s.decrypt(row.AlipayPublicKey); err != nil {
			return shared.BadRequest("配置自检失败: 支付宝公钥无法解密")
		}
		if strings.TrimSpace(row.NotifyUrl) == "" {
			missing = append(missing, "回调地址")
		} else if !validHTTPURL(row.NotifyUrl) {
			return shared.BadRequest("回调地址格式无效")
		}
		if len(missing) > 0 {
			return shared.BadRequest("配置不完整,缺少: " + strings.Join(missing, "、"))
		}
		if gw := strings.TrimSpace(row.Gateway); gw != "" && !validHTTPURL(gw) {
			return shared.BadRequest("网关地址格式无效")
		}
		return nil
	default:
		return shared.BadRequest("不支持的支付类型")
	}
}

func (s *Service) itemFromModel(row *models.PayChannel) ChannelItem {
	it := ChannelItem{
		ID:               strconv.FormatUint(row.ID, 10),
		Name:             row.Name,
		Driver:           row.Driver,
		DriverName:       driverNames[row.Driver],
		Status:           row.Status,
		AppId:            row.AppId,
		MchId:            row.MchId,
		MerchantSerialNo: row.MerchantSerialNo,
		Gateway:          row.Gateway,
		NotifyUrl:        row.NotifyUrl,
		Remark:           row.Remark,
		CreatedAt:        row.CreatedAt.Unix(),
		UpdatedAt:        row.UpdatedAt.Unix(),
	}
	if row.ApiV3Key != "" {
		it.ApiV3Key = maskedSecret
	}
	if row.MerchantPrivateKey != "" {
		it.MerchantPrivateKey = maskedSecret
	}
	if row.AppPrivateKey != "" {
		it.AppPrivateKey = maskedSecret
	}
	if row.AlipayPublicKey != "" {
		it.AlipayPublicKey = maskedSecret
	}
	return it
}
