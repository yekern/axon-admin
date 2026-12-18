package admin

import (
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	menusvc "axon-admin/internal/services/menu"
)

// MenuHandler 处理动态菜单与菜单管理接口。
type MenuHandler struct {
	service *menusvc.Service
}

// NewMenuHandler constructs MenuHandler.
func NewMenuHandler(service *menusvc.Service) *MenuHandler {
	return &MenuHandler{service: service}
}

// Menus handles GET /admin/api/auth/menus.
func (h *MenuHandler) Menus(c *router.Context) {
	res, err := h.service.AccessibleRoutes(c.Request.Context(), c.Identity(), c.Lang())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// MenuList handles GET /admin/api/menu/list.
func (h *MenuHandler) MenuList(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity(), c.Query("id"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// MenuDetail handles GET /admin/api/menu/detail.
func (h *MenuHandler) MenuDetail(c *router.Context) {
	res, err := h.service.Detail(c.Request.Context(), c.Identity(), c.Query("id"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// MenuCreate handles POST /admin/api/menu/create.
func (h *MenuHandler) MenuCreate(c *router.Context) {
	var in adminreq.MenuSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), menuSaveInputFrom(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// MenuUpdate handles POST /admin/api/menu/update.
func (h *MenuHandler) MenuUpdate(c *router.Context) {
	var in adminreq.MenuSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), menuSaveInputFrom(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// MenuDelete handles POST /admin/api/menu/delete.
func (h *MenuHandler) MenuDelete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func menuSaveInputFrom(in adminreq.MenuSaveRequest) menusvc.SaveInput {
	return menusvc.SaveInput{
		ID:         in.ID.Uint64(),
		Pid:        in.Pid.Uint64(),
		Name:       in.Name,
		Title:      in.Title,
		TitleI18n:  in.TitleI18n,
		Type:       in.Type,
		Icon:       in.Icon,
		Path:       in.Path,
		Component:  in.Component,
		Permission: in.Permission,
		Sort:       in.Sort,
		IsVisible:  in.IsVisible,
		Status:     in.Status,
	}
}
