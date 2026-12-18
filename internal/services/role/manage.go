// Package role 实现管理后台端的角色与角色权限分配业务逻辑。
package role

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/support"

	appconfig "axon-admin/config"
	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/response"
)

// Create 新增角色。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := s.normalize(ctx, in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureKeyUnique(ctx, normalized.Key, 0); aerr != nil {
		return nil, aerr
	}
	role := models.AdminRole{
		Name:      normalized.Name,
		Code:      normalized.Key,
		Status:    normalized.Status,
		Remark:    normalized.Remark,
		DataScope: normalized.DataScope,
	}
	if err := s.roles.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&role).Error; err != nil {
			return err
		}
		return replaceRoleDepts(tx, role.ID, normalized.DeptIDs)
	}); err != nil {
		return nil, shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return &response.IDResult{ID: strconv.FormatUint(role.ID, 10)}, nil
}

// Update 编辑角色。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*response.IDResult, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少角色 ID")
	}
	var existing models.AdminRole
	if err := s.roles.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	if aerr := s.guardDemoRole(existing.Code); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := s.normalize(ctx, in)
	if aerr != nil {
		return nil, aerr
	}
	if existing.Code == models.AdminSuperRoleCode {
		if normalized.Key != existing.Code {
			return nil, shared.BadRequest("内置超级管理员角色标识不可修改")
		}
		if normalized.Status != models.AdminStatusEnabled {
			return nil, shared.BadRequest("内置超级管理员角色不可停用")
		}
	}
	if aerr := s.ensureKeyUnique(ctx, normalized.Key, existing.ID); aerr != nil {
		return nil, aerr
	}
	existing.Name = normalized.Name
	existing.Code = normalized.Key
	existing.Status = normalized.Status
	existing.Remark = normalized.Remark
	existing.DataScope = normalized.DataScope
	if err := s.roles.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&existing).Select("*").Updates(&existing).Error; err != nil {
			return err
		}
		return replaceRoleDepts(tx, existing.ID, normalized.DeptIDs)
	}); err != nil {
		return nil, shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return &response.IDResult{ID: strconv.FormatUint(existing.ID, 10)}, nil
}

// Delete 删除角色（内置角色或已分配用户时拒绝）。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return aerr
	}
	id, aerr := parseRoleID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminRole
	if err := s.roles.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardDemoRole(existing.Code); aerr != nil {
		return aerr
	}
	if existing.Code == models.AdminSuperRoleCode {
		return shared.BadRequest("内置超级管理员角色不可删除")
	}
	var assigned int64
	if err := s.roles.DB().WithContext(ctx).Table("admin_user_role").Where("role_id = ?", id).Count(&assigned).Error; err != nil {
		return shared.Internal(err)
	}
	if assigned > 0 {
		return shared.BadRequest("角色已分配给用户，无法删除")
	}
	if err := s.roles.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", id).Delete(&models.AdminRoleMenu{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&models.AdminRoleDept{}).Error; err != nil {
			return err
		}
		return tx.Delete(&existing).Error
	}); err != nil {
		return shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return nil
}

// AssignPermissions 覆盖设置角色的菜单/按钮授权。
func (s *Service) AssignPermissions(ctx context.Context, identity *support.Identity, roleID uint64, permissionIDs []uint64) *axonhttp.Error {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return aerr
	}
	if roleID == 0 {
		return shared.BadRequest("缺少角色 ID")
	}
	var role models.AdminRole
	if err := s.roles.FirstByID(ctx, roleID, &role); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	if aerr := s.guardDemoRole(role.Code); aerr != nil {
		return aerr
	}
	ids := dedupeUint64(permissionIDs)
	if len(ids) > 0 {
		var count int64
		if err := s.roles.DB().WithContext(ctx).Model(&models.AdminMenu{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
			return shared.Internal(err)
		}
		if count != int64(len(ids)) {
			return shared.BadRequest("菜单权限不存在")
		}
	}
	if err := s.roles.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&models.AdminRoleMenu{}).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		links := make([]models.AdminRoleMenu, 0, len(ids))
		for _, menuID := range ids {
			links = append(links, models.AdminRoleMenu{RoleId: roleID, MenuId: menuID})
		}
		return tx.Create(&links).Error
	}); err != nil {
		return shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return nil
}

// MenuIDs 返回角色已分配的菜单 ID（内置超管返回全部菜单 ID）。
func (s *Service) MenuIDs(ctx context.Context, identity *support.Identity, rawRoleID string) ([]string, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	roleID, aerr := parseRoleID(rawRoleID)
	if aerr != nil {
		return nil, aerr
	}
	var role models.AdminRole
	if err := s.roles.FirstByID(ctx, roleID, &role); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	var ids []uint64
	if role.Code == models.AdminSuperRoleCode {
		if err := s.roles.DB().WithContext(ctx).Model(&models.AdminMenu{}).Order("id ASC").Pluck("id", &ids).Error; err != nil {
			return nil, shared.Internal(err)
		}
	} else {
		if err := s.roles.DB().WithContext(ctx).Table("admin_role_menu").Where("role_id = ?", roleID).Order("menu_id ASC").Pluck("menu_id", &ids).Error; err != nil {
			return nil, shared.Internal(err)
		}
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, strconv.FormatUint(id, 10))
	}
	return out, nil
}

// DeptIDs 返回角色自定义数据范围授权的部门 ID。
func (s *Service) DeptIDs(ctx context.Context, identity *support.Identity, rawRoleID string) ([]string, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.roles.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	roleID, aerr := parseRoleID(rawRoleID)
	if aerr != nil {
		return nil, aerr
	}
	var count int64
	if err := s.roles.DB().WithContext(ctx).Model(&models.AdminRole{}).Where("id = ?", roleID).Count(&count).Error; err != nil {
		return nil, shared.Internal(err)
	}
	if count == 0 {
		return nil, axonhttp.ErrNotFound
	}
	var ids []uint64
	if err := s.roles.DB().WithContext(ctx).Table("admin_role_dept").Where("role_id = ?", roleID).Order("dept_id ASC").Pluck("dept_id", &ids).Error; err != nil {
		return nil, shared.Internal(err)
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, strconv.FormatUint(id, 10))
	}
	return out, nil
}

func (s *Service) normalize(ctx context.Context, in SaveInput) (SaveInput, *axonhttp.Error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Key = strings.TrimSpace(in.Key)
	in.Remark = strings.TrimSpace(in.Remark)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	if in.DataScope == "" {
		in.DataScope = models.AdminDataScopeAll
	}
	switch {
	case in.Name == "":
		return in, shared.BadRequest("请输入角色名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("角色名称不能超过 64 个字符")
	case in.Key == "":
		return in, shared.BadRequest("请输入角色标识")
	case utf8.RuneCountInString(in.Key) > 64:
		return in, shared.BadRequest("角色标识不能超过 64 个字符")
	case utf8.RuneCountInString(in.Remark) > 255:
		return in, shared.BadRequest("角色描述不能超过 255 个字符")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("角色状态取值无效")
	}
	switch in.DataScope {
	case models.AdminDataScopeAll, models.AdminDataScopeDeptChildren, models.AdminDataScopeDept, models.AdminDataScopeSelf:
		in.DeptIDs = nil
	case models.AdminDataScopeCustom:
		in.DeptIDs = dedupeUint64(in.DeptIDs)
		if len(in.DeptIDs) > 0 {
			var count int64
			if err := s.roles.DB().WithContext(ctx).Model(&models.AdminDept{}).Where("id IN ?", in.DeptIDs).Count(&count).Error; err != nil {
				return in, shared.Internal(err)
			}
			if count != int64(len(in.DeptIDs)) {
				return in, shared.BadRequest("数据范围部门不存在")
			}
		}
	default:
		return in, shared.BadRequest("数据范围取值无效")
	}
	return in, nil
}

func (s *Service) ensureKeyUnique(ctx context.Context, key string, excludeID uint64) *axonhttp.Error {
	db := s.roles.DB().WithContext(ctx).Unscoped().Model(&models.AdminRole{}).Where("code = ?", key)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("角色标识已存在")
	}
	return nil
}

func replaceRoleDepts(tx *gorm.DB, roleID uint64, deptIDs []uint64) error {
	if err := tx.Where("role_id = ?", roleID).Delete(&models.AdminRoleDept{}).Error; err != nil {
		return err
	}
	if len(deptIDs) == 0 {
		return nil
	}
	links := make([]models.AdminRoleDept, 0, len(deptIDs))
	for _, deptID := range deptIDs {
		links = append(links, models.AdminRoleDept{RoleId: roleID, DeptId: deptID})
	}
	return tx.Create(&links).Error
}

func (s *Service) guardDemoRole(code string) *axonhttp.Error {
	if appconfig.ProtectEnabled(s.app) && strings.HasPrefix(strings.TrimSpace(code), "demo_") {
		return shared.BadRequest("演示环境禁止修改演示角色")
	}
	return nil
}

func (s *Service) invalidatePermissions(ctx context.Context) {
	if s == nil || s.app == nil {
		return
	}
	invalidator, ok := s.app.Authorizer().(interface{ InvalidateAll() error })
	if !ok {
		return
	}
	if err := invalidator.InvalidateAll(); err != nil {
		logger.WithContext(ctx).Error("admin role: invalidate permissions failed: " + err.Error())
	}
}

func parseRoleID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少角色 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的角色 ID")
	}
	return id, nil
}
