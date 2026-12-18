// Package dept 实现管理后台端的部门树管理业务逻辑。
package dept

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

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

// Node 是部门树节点（ID 字段字符串化，created_at 为 Unix 秒）。
type Node struct {
	ID         string  `json:"id"`
	ParentID   string  `json:"parent_id"`
	Name       string  `json:"name"`
	LeaderID   string  `json:"leader_id"`
	LeaderName string  `json:"leader_name"`
	Sort       int     `json:"sort"`
	Status     string  `json:"status"`
	CreatedAt  int64   `json:"created_at"`
	Children   []*Node `json:"children"`
}

// SaveInput 是部门新增/编辑的业务入参（更新时忽略 ParentID，保持原上级）。
type SaveInput struct {
	ID       uint64
	ParentID uint64
	Name     string
	LeaderID uint64
	Sort     int
	Status   string
}

// Service 负责部门树 CRUD。
type Service struct {
	app   *axon.Application
	depts *repositories.AdminDeptRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{app: app, depts: repositories.NewAdminDeptRepository(app)}
}

// Tree 返回部门树（全量、含停用）。
func (s *Service) Tree(ctx context.Context, identity *support.Identity) ([]*Node, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.depts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	var rows []models.AdminDept
	if err := s.depts.DB().WithContext(ctx).Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	leaders := map[uint64]string{}
	leaderIDs := make([]uint64, 0)
	for i := range rows {
		if rows[i].LeaderId != 0 {
			leaderIDs = append(leaderIDs, rows[i].LeaderId)
		}
	}
	if len(leaderIDs) > 0 {
		type leaderRow struct {
			Id       uint64
			Username string
			Nickname string
		}
		var lrows []leaderRow
		if err := s.depts.DB().WithContext(ctx).Table("admin_user").Select("id, username, nickname").
			Where("id IN ? AND deleted_at IS NULL", leaderIDs).Scan(&lrows).Error; err != nil {
			return nil, shared.Internal(err)
		}
		for _, lr := range lrows {
			if lr.Nickname != "" {
				leaders[lr.Id] = lr.Nickname
			} else {
				leaders[lr.Id] = lr.Username
			}
		}
	}
	return buildTree(rows, leaders), nil
}

// Create 新增部门。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.depts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := normalizeSaveInput(in, true)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateParent(ctx, normalized.ParentID); aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateLeader(ctx, normalized.LeaderID); aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, normalized.ParentID, normalized.Name, 0); aerr != nil {
		return nil, aerr
	}
	dept := models.AdminDept{
		ParentId: normalized.ParentID,
		Name:     normalized.Name,
		LeaderId: normalized.LeaderID,
		Sort:     normalized.Sort,
		Status:   normalized.Status,
	}
	if err := s.depts.Create(ctx, &dept); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(dept.ID, 10)}, nil
}

// Update 编辑部门名称/负责人/排序/状态（不修改上级部门）。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.depts.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少部门 ID")
	}
	var existing models.AdminDept
	if err := s.depts.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, aerr := normalizeSaveInput(in, false)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateLeader(ctx, normalized.LeaderID); aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, existing.ParentId, normalized.Name, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.Name = normalized.Name
	existing.LeaderId = normalized.LeaderID
	existing.Sort = normalized.Sort
	existing.Status = normalized.Status
	if err := s.depts.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除空部门（无子部门且无用户）。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, id uint64) *axonhttp.Error {
	if _, aerr := rbac.AccessFor(ctx, s.depts.DB(), s.app.Cache(), identity); aerr != nil {
		return aerr
	}
	if id == 0 {
		return shared.BadRequest("缺少部门 ID")
	}
	var existing models.AdminDept
	if err := s.depts.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	children, err := s.depts.Count(ctx, "parent_id = ?", id)
	if err != nil {
		return shared.Internal(err)
	}
	if children > 0 {
		return shared.BadRequest("存在子部门，无法删除")
	}
	var users int64
	if err := s.depts.DB().WithContext(ctx).Table("admin_user_dept").Where("dept_id = ?", id).Count(&users).Error; err != nil {
		return shared.Internal(err)
	}
	if users > 0 {
		return shared.BadRequest("部门下存在用户，无法删除")
	}
	if err := s.depts.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("dept_id = ?", id).Delete(&models.AdminRoleDept{}).Error; err != nil {
			return err
		}
		return tx.Delete(&existing).Error
	}); err != nil {
		return shared.Internal(err)
	}
	return nil
}

func normalizeSaveInput(in SaveInput, isCreate bool) (SaveInput, *axonhttp.Error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	switch {
	case in.Name == "":
		return in, shared.BadRequest("请输入部门名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("部门名称不能超过 64 个字符")
	case in.Sort < 0 || in.Sort > 9999:
		return in, shared.BadRequest("排序值范围为 0-9999")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("部门状态取值无效")
	case isCreate && in.ID != 0:
		// create 时忽略调用方传入的 id
		in.ID = 0
	}
	return in, nil
}

func (s *Service) validateParent(ctx context.Context, parentID uint64) *axonhttp.Error {
	if parentID == 0 {
		return nil
	}
	var count int64
	if err := s.depts.DB().WithContext(ctx).Model(&models.AdminDept{}).Where("id = ?", parentID).Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count == 0 {
		return shared.BadRequest("父级部门不存在")
	}
	return nil
}

func (s *Service) validateLeader(ctx context.Context, leaderID uint64) *axonhttp.Error {
	if leaderID == 0 {
		return nil
	}
	var count int64
	if err := s.depts.DB().WithContext(ctx).Table("admin_user").Where("id = ? AND deleted_at IS NULL", leaderID).Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count == 0 {
		return shared.BadRequest("负责人不存在")
	}
	return nil
}

func (s *Service) ensureNameUnique(ctx context.Context, parentID uint64, name string, excludeID uint64) *axonhttp.Error {
	db := s.depts.DB().WithContext(ctx).Model(&models.AdminDept{}).Where("parent_id = ? AND name = ?", parentID, name)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("同级部门名称已存在")
	}
	return nil
}

func buildTree(rows []models.AdminDept, leaders map[uint64]string) []*Node {
	nodes := make(map[uint64]*Node, len(rows))
	for i := range rows {
		d := &rows[i]
		nodes[d.ID] = &Node{
			ID:         strconv.FormatUint(d.ID, 10),
			ParentID:   strconv.FormatUint(d.ParentId, 10),
			Name:       d.Name,
			LeaderID:   strconv.FormatUint(d.LeaderId, 10),
			LeaderName: leaders[d.LeaderId],
			Sort:       d.Sort,
			Status:     d.Status,
			CreatedAt:  d.CreatedAt.Unix(),
			Children:   make([]*Node, 0),
		}
	}
	roots := make([]*Node, 0, len(rows))
	for i := range rows {
		d := &rows[i]
		node := nodes[d.ID]
		if d.ParentId != 0 {
			if parent, ok := nodes[d.ParentId]; ok && parent != node {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots
}
