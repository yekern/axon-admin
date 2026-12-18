// Package menu 实现管理后台端的动态菜单与菜单管理业务逻辑。
package menu

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

// Create 新增目录/菜单/按钮。
func (s *Service) Create(ctx context.Context, identity *support.Identity, in SaveInput) (*MenuItem, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	normalized, aerr := normalizeSaveInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateParent(ctx, 0, normalized.Pid); aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, normalized.Name, 0); aerr != nil {
		return nil, aerr
	}
	titleI18n, err := marshalTitleI18n(normalized.TitleI18n)
	if err != nil {
		return nil, shared.Internal(err)
	}
	menu := models.AdminMenu{
		Pid:        normalized.Pid,
		Name:       normalized.Name,
		Title:      normalized.Title,
		TitleI18n:  titleI18n,
		Type:       normalized.Type,
		Icon:       normalized.Icon,
		Path:       normalized.Path,
		Component:  normalized.Component,
		Permission: normalized.Permission,
		Sort:       normalized.Sort,
		IsVisible:  normalized.IsVisible,
		Status:     normalized.Status,
	}
	if err := s.menus.Create(ctx, &menu); err != nil {
		return nil, shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return menuItemFromModel(&menu), nil
}

// Update 编辑目录/菜单/按钮。
func (s *Service) Update(ctx context.Context, identity *support.Identity, in SaveInput) (*MenuItem, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	if in.ID == 0 {
		return nil, shared.BadRequest("缺少菜单 ID")
	}
	var existing models.AdminMenu
	if err := s.menus.FirstByID(ctx, in.ID, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	normalized, aerr := normalizeSaveInput(in)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.validateParent(ctx, existing.ID, normalized.Pid); aerr != nil {
		return nil, aerr
	}
	if aerr := s.ensureNameUnique(ctx, normalized.Name, existing.ID); aerr != nil {
		return nil, aerr
	}
	if existing.Permission != "" && existing.Permission != normalized.Permission && s.permissionReferenced(existing.Permission) {
		return nil, shared.BadRequest("权限码仍被接口使用，无法修改")
	}
	if normalized.Type == models.AdminMenuTypeButton {
		children, err := s.menus.Count(ctx, "pid = ?", existing.ID)
		if err != nil {
			return nil, shared.Internal(err)
		}
		if children > 0 {
			return nil, shared.BadRequest("存在子菜单，不能改为按钮")
		}
	}
	titleI18n, err := marshalTitleI18n(normalized.TitleI18n)
	if err != nil {
		return nil, shared.Internal(err)
	}
	existing.Pid = normalized.Pid
	existing.Name = normalized.Name
	existing.Title = normalized.Title
	existing.TitleI18n = titleI18n
	existing.Type = normalized.Type
	existing.Icon = normalized.Icon
	existing.Path = normalized.Path
	existing.Component = normalized.Component
	existing.Permission = normalized.Permission
	existing.Sort = normalized.Sort
	existing.IsVisible = normalized.IsVisible
	existing.Status = normalized.Status
	if err := s.menus.Update(ctx, &existing); err != nil {
		return nil, shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return menuItemFromModel(&existing), nil
}

// Delete 删除菜单并清理角色授权；存在子菜单或权限码仍被路由使用时拒绝。
func (s *Service) Delete(ctx context.Context, identity *support.Identity, rawID string) *axonhttp.Error {
	if _, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity); aerr != nil {
		return aerr
	}
	id, aerr := parseMenuID(rawID)
	if aerr != nil {
		return aerr
	}
	var existing models.AdminMenu
	if err := s.menus.FirstByID(ctx, id, &existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return axonhttp.ErrNotFound
		}
		return shared.Internal(err)
	}
	children, err := s.menus.Count(ctx, "pid = ?", existing.ID)
	if err != nil {
		return shared.Internal(err)
	}
	if children > 0 {
		return shared.BadRequest("存在子菜单，无法删除")
	}
	if existing.Permission != "" && s.permissionReferenced(existing.Permission) {
		return shared.BadRequest("权限码仍被接口使用，无法删除")
	}
	if err := s.menus.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("menu_id = ?", existing.ID).Delete(&models.AdminRoleMenu{}).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id = ?", existing.ID).Delete(&models.AdminUserExtraPermission{}).Error; err != nil {
			return err
		}
		return tx.Delete(&existing).Error
	}); err != nil {
		return shared.Internal(err)
	}
	s.invalidatePermissions(ctx)
	return nil
}

func parseMenuID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少菜单 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的菜单 ID")
	}
	return id, nil
}

func normalizeSaveInput(in SaveInput) (SaveInput, *axonhttp.Error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Title = strings.TrimSpace(in.Title)
	in.Icon = strings.TrimSpace(in.Icon)
	in.Path = strings.TrimSpace(in.Path)
	in.Component = strings.TrimSpace(in.Component)
	in.Permission = strings.TrimSpace(in.Permission)
	if in.IsVisible == "" {
		in.IsVisible = models.AdminStatusEnabled
	}
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}

	switch {
	case in.Name == "":
		return in, shared.BadRequest("请输入菜单名称")
	case utf8.RuneCountInString(in.Name) > 64:
		return in, shared.BadRequest("菜单名称不能超过 64 个字符")
	case in.Title == "":
		return in, shared.BadRequest("请输入菜单标题")
	case utf8.RuneCountInString(in.Title) > 64:
		return in, shared.BadRequest("菜单标题不能超过 64 个字符")
	case in.Type < models.AdminMenuTypeDir || in.Type > models.AdminMenuTypeButton:
		return in, shared.BadRequest("无效的菜单类型")
	case in.Sort < 0 || in.Sort > 999:
		return in, shared.BadRequest("排序值范围为 0-999")
	case utf8.RuneCountInString(in.Icon) > 128:
		return in, shared.BadRequest("菜单图标不能超过 128 个字符")
	case utf8.RuneCountInString(in.Path) > 255:
		return in, shared.BadRequest("路由路径不能超过 255 个字符")
	case utf8.RuneCountInString(in.Component) > 255:
		return in, shared.BadRequest("组件路径不能超过 255 个字符")
	case utf8.RuneCountInString(in.Permission) > 128:
		return in, shared.BadRequest("权限标识不能超过 128 个字符")
	case in.IsVisible != models.AdminStatusEnabled && in.IsVisible != models.AdminStatusDisabled:
		return in, shared.BadRequest("是否可见取值无效")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("是否启用取值无效")
	case in.Type != models.AdminMenuTypeButton && in.Path == "":
		return in, shared.BadRequest("请输入路由路径")
	case in.Type == models.AdminMenuTypeButton && in.Permission == "":
		return in, shared.BadRequest("请输入权限标识")
	}

	if in.TitleI18n != nil {
		clean := make(map[string]string, len(in.TitleI18n))
		for lang, title := range in.TitleI18n {
			lang = strings.TrimSpace(lang)
			title = strings.TrimSpace(title)
			if lang == "" || title == "" {
				continue
			}
			if utf8.RuneCountInString(title) > 128 {
				return in, shared.BadRequest("多语言标题不能超过 128 个字符")
			}
			clean[lang] = title
		}
		in.TitleI18n = clean
	}
	return in, nil
}

func marshalTitleI18n(m map[string]string) (string, error) {
	if len(m) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *Service) validateParent(ctx context.Context, selfID, pid uint64) *axonhttp.Error {
	if pid == 0 {
		return nil
	}
	if selfID != 0 && pid == selfID {
		return shared.BadRequest("父级菜单不能选择自身")
	}
	var parent models.AdminMenu
	if err := s.menus.FirstByID(ctx, pid, &parent); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.BadRequest("父级菜单不存在")
		}
		return shared.Internal(err)
	}
	if parent.Type == models.AdminMenuTypeButton {
		return shared.BadRequest("按钮不能作为父级菜单")
	}
	if selfID == 0 {
		return nil
	}
	cur := parent
	for depth := 0; depth < 100; depth++ {
		if cur.ID == selfID {
			return shared.BadRequest("父级菜单不能选择自身或其子菜单")
		}
		if cur.Pid == 0 {
			break
		}
		var next models.AdminMenu
		if err := s.menus.FirstByID(ctx, cur.Pid, &next); err != nil {
			break
		}
		cur = next
	}
	return nil
}

func (s *Service) ensureNameUnique(ctx context.Context, name string, excludeID uint64) *axonhttp.Error {
	var existing models.AdminMenu
	err := s.menus.First(ctx, &existing, "name = ?", name)
	if err == nil {
		if existing.ID != excludeID {
			return shared.BadRequest("菜单名称已存在")
		}
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return shared.Internal(err)
}

func (s *Service) permissionReferenced(code string) bool {
	if code == "" || s == nil || s.app == nil || s.app.Router() == nil {
		return false
	}
	for _, rt := range s.app.Router().Routes() {
		for _, required := range rt.Permissions {
			for _, part := range strings.Split(required, "|") {
				if strings.TrimSpace(part) == code {
					return true
				}
			}
		}
	}
	return false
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
		logger.WithContext(ctx).Error("admin menu: invalidate permissions failed: " + err.Error())
	}
}
