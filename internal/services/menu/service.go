// Package menu 实现管理后台端的动态菜单与菜单管理业务逻辑。
package menu

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
)

type Service struct {
	app   *axon.Application
	menus *repositories.AdminMenuRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:   app,
		menus: repositories.NewAdminMenuRepository(app),
	}
}

// AccessibleRoutes 返回当前用户可见的动态路由树（仅启用目录/菜单）。
func (s *Service) AccessibleRoutes(ctx context.Context, identity *support.Identity, lang string) ([]*RouteNode, *axonhttp.Error) {
	access, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity)
	if aerr != nil {
		return nil, aerr
	}
	var rows []models.AdminMenu
	db := s.menus.DB().WithContext(ctx).
		Where("admin_menu.status = ? AND admin_menu.type IN ?", models.AdminStatusEnabled, []int{models.AdminMenuTypeDir, models.AdminMenuTypeMenu}).
		Order("admin_menu.sort ASC, admin_menu.id ASC")
	if !access.IsSuper {
		db = db.Joins("JOIN admin_role_menu ON admin_role_menu.menu_id = admin_menu.id").
			Joins("JOIN admin_role ON admin_role.id = admin_role_menu.role_id").
			Joins("JOIN admin_user_role ON admin_user_role.role_id = admin_role_menu.role_id").
			Where("admin_user_role.user_id = ?", access.User.ID).
			Where("admin_role.status = ? AND admin_role.deleted_at IS NULL", models.AdminStatusEnabled).
			Distinct("admin_menu.*")
	}
	if err := db.Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	return buildRouteTree(rows, lang), nil
}

// List 返回菜单树（供菜单管理页展示）；rawParentID 非空非 0 时返回其直接子级。
func (s *Service) List(ctx context.Context, identity *support.Identity, rawParentID string) ([]*MenuItem, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	db := s.menus.DB().WithContext(ctx).Order("sort ASC, id ASC")
	if rawParentID != "" && rawParentID != "0" {
		pid, err := strconv.ParseUint(rawParentID, 10, 64)
		if err != nil {
			return nil, shared.BadRequest("无效的菜单 ID")
		}
		db = db.Where("pid = ?", pid)
	}
	var rows []models.AdminMenu
	if err := db.Find(&rows).Error; err != nil {
		return nil, shared.Internal(err)
	}
	return buildMenuItems(rows), nil
}

// Detail 返回单个菜单详情。
func (s *Service) Detail(ctx context.Context, identity *support.Identity, rawID string) (*MenuItem, *axonhttp.Error) {
	if _, aerr := rbac.AccessFor(ctx, s.menus.DB(), s.app.Cache(), identity); aerr != nil {
		return nil, aerr
	}
	id, aerr := parseMenuID(rawID)
	if aerr != nil {
		return nil, aerr
	}
	var menu models.AdminMenu
	if err := s.menus.FirstByID(ctx, id, &menu); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, axonhttp.ErrNotFound
		}
		return nil, shared.Internal(err)
	}
	return menuItemFromModel(&menu), nil
}

func menuItemFromModel(m *models.AdminMenu) *MenuItem {
	return &MenuItem{
		ID:         strconv.FormatUint(m.ID, 10),
		Pid:        strconv.FormatUint(m.Pid, 10),
		Name:       m.Name,
		Title:      m.Title,
		TitleI18n:  parseTitleI18n(m.TitleI18n),
		Type:       m.Type,
		Icon:       m.Icon,
		Path:       m.Path,
		Component:  m.Component,
		Permission: m.Permission,
		Sort:       m.Sort,
		IsVisible:  m.IsVisible,
		Status:     m.Status,
	}
}

func buildMenuItems(rows []models.AdminMenu) []*MenuItem {
	nodes := make(map[uint64]*MenuItem, len(rows))
	for i := range rows {
		m := &rows[i]
		nodes[m.ID] = menuItemFromModel(m)
	}
	roots := make([]*MenuItem, 0, len(rows))
	for i := range rows {
		m := &rows[i]
		node := nodes[m.ID]
		if m.Pid != 0 {
			if parent, ok := nodes[m.Pid]; ok && parent.ID != node.ID {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots
}

func buildRouteTree(rows []models.AdminMenu, lang string) []*RouteNode {
	nodes := make(map[uint64]*RouteNode, len(rows))
	for i := range rows {
		m := &rows[i]
		rank := m.Sort
		if rank <= 0 {
			rank = 1
		}
		nodes[m.ID] = &RouteNode{
			Path:      m.Path,
			Name:      m.Name,
			Component: m.Component,
			Meta: RouteMeta{
				Title:     localizedTitle(m.Title, m.TitleI18n, lang),
				TitleI18n: routeTitleI18n(m.Title, m.TitleI18n),
				Icon:      m.Icon,
				Rank:      rank,
				ShowLink:  m.IsVisible == models.AdminStatusEnabled,
			},
			dir: m.Type == models.AdminMenuTypeDir,
		}
	}
	roots := make([]*RouteNode, 0, len(rows))
	for i := range rows {
		m := &rows[i]
		node := nodes[m.ID]
		if m.Pid != 0 {
			if parent, ok := nodes[m.Pid]; ok && parent.dir && parent != node {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	kept := make([]*RouteNode, 0, len(roots))
	for _, root := range roots {
		if pruneRouteNode(root) {
			kept = append(kept, root)
		}
	}
	return kept
}

func pruneRouteNode(node *RouteNode) bool {
	if !node.dir {
		return true
	}
	kept := node.Children[:0]
	for _, child := range node.Children {
		if pruneRouteNode(child) {
			kept = append(kept, child)
		}
	}
	node.Children = kept
	return len(kept) > 0
}

func parseTitleI18n(raw string) map[string]string {
	out := map[string]string{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[string]string{}
	}
	return out
}

func routeTitleI18n(title, raw string) map[string]string {
	translations := parseTitleI18n(raw)
	if translations["zh"] == "" {
		translations["zh"] = title
	}
	return translations
}

func localizedTitle(title, raw, lang string) string {
	translations := parseTitleI18n(raw)
	if lang != "" {
		if v := translations[lang]; v != "" {
			return v
		}
	}
	if v := translations["zh"]; v != "" {
		return v
	}
	return title

}
