// Package role 实现管理后台端的角色与角色权限分配业务逻辑。
package role

import (
	"context"
	"strconv"
	"strings"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
)

type Service struct {
	app   *axon.Application
	roles *repositories.AdminRoleRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, roles: repositories.NewAdminRoleRepository(app)}
}

// List 返回角色分页列表。
func (s *Service) List(ctx context.Context, identity *support.Identity, q ListQuery) (*database.ListResult[Item], *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	db := s.roles.DB().WithContext(ctx).Model(&models.AdminRole{})
	if name := strings.TrimSpace(q.Name); name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.AdminRole
	if err := db.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		items = append(items, itemFromModel(&rows[i]))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// All 返回全部角色下拉选项（供用户表单选择）。
func (s *Service) All(ctx context.Context, identity *support.Identity) ([]Option, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.AdminRole
	if err := s.roles.DB().WithContext(ctx).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]Option, 0, len(rows))
	for i := range rows {
		out = append(out, Option{
			ID:     strconv.FormatUint(rows[i].ID, 10),
			Name:   rows[i].Name,
			Key:    rows[i].Code,
			Status: rows[i].Status,
		})
	}
	return out, nil
}

func dedupeUint64(ids []uint64) []uint64 {
	seen := make(map[uint64]bool, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func itemFromModel(m *models.AdminRole) Item {
	return Item{
		ID:        strconv.FormatUint(m.ID, 10),
		Name:      m.Name,
		Key:       m.Code,
		Status:    m.Status,
		Remark:    m.Remark,
		DataScope: m.DataScope,
		CreatedAt: m.CreatedAt.Unix(),
		UpdatedAt: m.UpdatedAt.Unix(),
	}
}
