// Package post 实现管理后台端的岗位管理业务逻辑。
package post

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
	"axon-admin/internal/shared/response"
)

// ListQuery 是岗位分页查询条件。
type ListQuery struct {
	database.Query
	Keyword string
}

// Item 是岗位列表项。
type Item struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	Remark    string `json:"remark"`
	CreatedAt int64  `json:"created_at"`
}

// SaveInput 是岗位新增/编辑的业务入参。
type SaveInput struct {
	ID     uint64
	Code   string
	Name   string
	Sort   int
	Status string
	Remark string
}

// Service 负责岗位 CRUD。
type Service struct {
	app   *axon.Application
	posts *repositories.AdminPostRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, posts: repositories.NewAdminPostRepository(app)}
}

// List 返回岗位分页列表（编码/名称模糊查询）。
func (s *Service) List(ctx context.Context, identity *support.Identity, q ListQuery) (*database.ListResult[Item], *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.posts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	db := s.posts.DB().WithContext(ctx).Model(&models.AdminPost{})
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("(code LIKE ? OR name LIKE ?)", like, like)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, shared.Internal(err)
	}
	var rows []models.AdminPost
	if err := db.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	items := make([]Item, 0, len(rows))
	for i := range rows {
		items = append(items, itemFromModel(&rows[i]))
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Create 新增岗位。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.posts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := normalizeSaveInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureCodeUnique(ctx, normalized.Code, 0); aerr != nil {
		return nil, aerr
	}
	post := models.AdminPost{
		Code:   normalized.Code,
		Name:   normalized.Name,
		Sort:   normalized.Sort,
		Status: normalized.Status,
		Remark: normalized.Remark,
	}
	if err := s.posts.Create(ctx, &post); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(post.ID, 10)}, nil
}

// Update 编辑岗位。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.posts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少岗位 ID")
	}
	var existing models.AdminPost
	if err := s.posts.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, aerr := normalizeSaveInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureCodeUnique(ctx, normalized.Code, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.Code = normalized.Code
	existing.Name = normalized.Name
	existing.Sort = normalized.Sort
	existing.Status = normalized.Status
	existing.Remark = normalized.Remark
	if err := s.posts.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除岗位（已分配给用户时拒绝）。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, id uint64) *axonhttp.Error {
	if _, aerr := rbac.AccessFor(ctx, s.posts.DB(), s.app.Cache(), identity); aerr != nil {
		return aerr
	}
	if id == 0 {
		return shared.BadRequest("缺少岗位 ID")
	}
	var existing models.AdminPost
	if err := s.posts.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	var assigned int64
	if err := s.posts.DB().WithContext(ctx).Table("admin_user_post").Where("post_id = ?", id).Count(&assigned).Error; err != nil {
		return shared.Internal(err)
	}
	if assigned > 0 {
		return shared.BadRequest("岗位已分配给用户，无法删除")
	}
	if err := s.posts.Delete(ctx, &existing); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func normalizeSaveInput(in SaveInput) (SaveInput, *axonhttp.Error) {
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	in.Remark = strings.TrimSpace(in.Remark)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	switch {
	case in.Code == "":
		return in, shared.BadRequest("请输入岗位编码")
	case utf8.RuneCountInString(in.Code) > 64:
		return in, shared.BadRequest("岗位编码不能超过 64 个字符")
	case in.Name == "":
		return in, shared.BadRequest("请输入岗位名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("岗位名称不能超过 64 个字符")
	case in.Sort < 0 || in.Sort > 9999:
		return in, shared.BadRequest("排序值范围为 0-9999")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("岗位状态取值无效")
	case utf8.RuneCountInString(in.Remark) > 255:
		return in, shared.BadRequest("备注不能超过 255 个字符")
	}
	return in, nil
}

func (s *Service) ensureCodeUnique(ctx context.Context, code string, excludeID uint64) *axonhttp.Error {
	db := s.posts.DB().WithContext(ctx).Unscoped().Model(&models.AdminPost{}).Where("code = ?", code)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("岗位编码已存在")
	}
	return nil
}

func itemFromModel(m *models.AdminPost) Item {
	return Item{
		ID:        strconv.FormatUint(m.ID, 10),
		Code:      m.Code,
		Name:      m.Name,
		Sort:      m.Sort,
		Status:    m.Status,
		Remark:    m.Remark,
		CreatedAt: m.CreatedAt.Unix(),
	}
}
