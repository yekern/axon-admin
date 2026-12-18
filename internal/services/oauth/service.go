// Package oauth 实现三方登录渠道配置(微信/支付宝)、密钥加密脱敏与配置自检。
package oauth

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

// Service 负责三方登录渠道配置。
type Service struct {
	app  *axon.Application
	repo *repositories.OauthChannelRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, repo: repositories.NewOauthChannelRepository(app)}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.repo.DB(), s.app.Cache(), identity)
}

// List 返回全部渠道(每平台一行,已脱敏)。
func (s *Service) List(ctx context.Context, identity *support.Identity) ([]ChannelItem, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.OauthChannel
	if err := s.repo.DB().WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]ChannelItem, 0, len(rows))
	for i := range rows {
		out = append(out, s.itemFromModel(&rows[i]))
	}
	return out, nil
}

// Create 新增渠道(driver 全局唯一)。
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

// Update 更新渠道:driver 不可变更,密钥留空保持原值,extra_json 留空保持原值/非空合并。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少渠道 ID")
	}
	var existing models.OauthChannel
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
	// 保留身份与创建时间,更新可变字段。
	existing.Name = built.Name
	existing.Status = built.Status
	existing.AppId = built.AppId
	existing.AppSecret = built.AppSecret
	existing.PrivateKey = built.PrivateKey
	existing.ExtraJson = built.ExtraJson
	existing.Remark = built.Remark
	if err := s.repo.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除渠道(软删除,释放平台标识)。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var row models.OauthChannel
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

// Test 执行配置字段完整性自检(不发起真实授权请求)。
func (s *Service) Test(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return aerr
	}
	id, aerr := parseID(rawID)
	if aerr != nil {
		return aerr
	}
	var row models.OauthChannel
	if err := s.repo.FirstByID(ctx, strconv.FormatUint(id, 10), &row); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	switch row.Driver {
	case "wechat":
		missing := make([]string, 0, 2)
		if strings.TrimSpace(row.AppId) == "" {
			missing = append(missing, "AppID")
		}
		if strings.TrimSpace(row.AppSecret) == "" {
			missing = append(missing, "AppSecret")
		} else if _, err := s.decrypt(row.AppSecret); err != nil {
			return shared.BadRequest("配置自检失败: AppSecret 无法解密")
		}
		if len(missing) > 0 {
			return shared.BadRequest("配置不完整,缺少: " + strings.Join(missing, "、"))
		}
		return nil
	case "alipay":
		missing := make([]string, 0, 3)
		if strings.TrimSpace(row.AppId) == "" {
			missing = append(missing, "AppID")
		}
		if strings.TrimSpace(row.PrivateKey) == "" {
			missing = append(missing, "应用私钥")
		} else if _, err := s.decrypt(row.PrivateKey); err != nil {
			return shared.BadRequest("配置自检失败: 应用私钥无法解密")
		}
		extra := decodeExtra(row.ExtraJson)
		if strings.TrimSpace(extra["alipay_public_key"]) == "" {
			missing = append(missing, "支付宝公钥")
		} else if _, err := s.decrypt(extra["alipay_public_key"]); err != nil {
			return shared.BadRequest("配置自检失败: 支付宝公钥无法解密")
		}
		if len(missing) > 0 {
			return shared.BadRequest("配置不完整,缺少: " + strings.Join(missing, "、"))
		}
		if gw := strings.TrimSpace(extra["gateway"]); gw != "" && !validHTTPURL(gw) {
			return shared.BadRequest("网关地址格式无效")
		}
		return nil
	default:
		return shared.BadRequest("不支持的登录平台")
	}
}

func (s *Service) itemFromModel(row *models.OauthChannel) ChannelItem {
	it := ChannelItem{
		ID:         strconv.FormatUint(row.ID, 10),
		Name:       row.Name,
		Driver:     row.Driver,
		DriverName: driverNames[row.Driver],
		Status:     row.Status,
		AppId:      row.AppId,
		Remark:     row.Remark,
		CreatedAt:  row.CreatedAt.Unix(),
		UpdatedAt:  row.UpdatedAt.Unix(),
	}
	if row.AppSecret != "" {
		it.AppSecret = maskedSecret
	}
	if row.PrivateKey != "" {
		it.PrivateKey = maskedSecret
	}
	it.ExtraJson = maskExtraJSON(row.ExtraJson)
	return it
}
