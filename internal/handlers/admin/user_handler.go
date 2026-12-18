package admin

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	usersvc "axon-admin/internal/services/user"
	"axon-admin/internal/shared"
)

// UserHandler 处理组织架构页的用户管理与临时权限接口。
type UserHandler struct {
	service *usersvc.Service
}

// NewUserHandler constructs UserHandler.
func NewUserHandler(service *usersvc.Service) *UserHandler {
	return &UserHandler{service: service}
}

// UserList handles GET /admin/api/user/list.
func (h *UserHandler) UserList(c *router.Context) {
	q, ok := parseUserListQuery(c)
	if !ok {
		return
	}
	res, err := h.service.List(c.Request.Context(), c.Identity(), q)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// UserExport handles GET /admin/api/user/export.
func (h *UserHandler) UserExport(c *router.Context) {
	q, ok := parseUserListQuery(c)
	if !ok {
		return
	}
	data, filename, err := h.service.Export(c.Request.Context(), c.Identity(), q)
	if err != nil {
		c.Fail(err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="users.xlsx"; filename*=UTF-8''`+url.PathEscape(filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// UserCreate handles POST /admin/api/user/create.
func (h *UserHandler) UserCreate(c *router.Context) {
	var in adminreq.UserSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), userSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// UserUpdate handles POST /admin/api/user/update.
func (h *UserHandler) UserUpdate(c *router.Context) {
	var in adminreq.UserSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), userSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// UserDelete handles POST /admin/api/user/delete?id=.
func (h *UserHandler) UserDelete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// UserKick handles POST /admin/api/user/kick?id=.
func (h *UserHandler) UserKick(c *router.Context) {
	if err := h.service.Kick(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// UserReset2FA handles POST /admin/api/user/reset-2fa?id=.
func (h *UserHandler) UserReset2FA(c *router.Context) {
	if err := h.service.Reset2FA(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// UserExtraPermissions handles GET /admin/api/user/extra-permissions?id=.
func (h *UserHandler) UserExtraPermissions(c *router.Context) {
	res, err := h.service.ExtraPermissions(c.Request.Context(), c.Identity(), c.Query("id"))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// UserExtraGrant handles POST /admin/api/user/extra-permissions/grant.
func (h *UserHandler) UserExtraGrant(c *router.Context) {
	var in adminreq.ExtraGrantRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.GrantExtraPermissions(c.Request.Context(), c.Identity(), usersvc.ExtraGrantInput{
		UserID:    in.UserID.Uint64(),
		MenuIDs:   []uint64(in.MenuIDs),
		ExpiresAt: in.ExpiresAt,
		Reason:    in.Reason,
	}); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// UserExtraRevoke handles POST /admin/api/user/extra-permissions/revoke.
func (h *UserHandler) UserExtraRevoke(c *router.Context) {
	var in adminreq.ExtraRevokeRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.RevokeExtraPermissions(c.Request.Context(), c.Identity(), in.UserID.Uint64(), []uint64(in.MenuIDs)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func parseUserListQuery(c *router.Context) (usersvc.ListQuery, bool) {
	q := usersvc.ListQuery{
		Query:           database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Keyword:         c.Query("keyword"),
		Status:          c.Query("status"),
		IncludeChildren: parseBoolQuery(c.Query("include_children")),
		NoDept:          parseBoolQuery(c.Query("no_dept")),
	}
	if raw := strings.TrimSpace(c.Query("dept_id")); raw != "" && raw != "0" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			c.Fail(shared.BadRequest("无效的部门 ID"))
			return q, false
		}
		q.DeptID = id
	}
	return q, true
}

func userSaveInput(in adminreq.UserSaveRequest) usersvc.SaveInput {
	return usersvc.SaveInput{
		ID:        in.ID.Uint64(),
		Username:  in.Username,
		Password:  in.Password,
		Nickname:  in.Nickname,
		Email:     in.Email,
		Mobile:    in.Mobile,
		Status:    in.Status,
		DeptID:    in.DeptID.Uint64(),
		DeptIDs:   []uint64(in.DeptIDs),
		PostIDs:   []uint64(in.PostIDs),
		RoleIDs:   []uint64(in.RolesID),
		ExpiresAt: in.ExpiresAt,
	}
}

func queryInt(c *router.Context, key string, def int) int {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	return n
}

func parseBoolQuery(raw string) bool {
	raw = strings.TrimSpace(strings.ToLower(raw))
	return raw == "true" || raw == "1"
}
