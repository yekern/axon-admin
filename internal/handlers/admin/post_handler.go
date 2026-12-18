package admin

import (
	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	postsvc "axon-admin/internal/services/post"
)

// PostHandler 处理岗位管理接口。
type PostHandler struct {
	service *postsvc.Service
}

// NewPostHandler constructs PostHandler.
func NewPostHandler(service *postsvc.Service) *PostHandler {
	return &PostHandler{service: service}
}

// PostList handles GET /admin/api/org/post/list.
func (h *PostHandler) PostList(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity(), postsvc.ListQuery{
		Query:   database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Keyword: c.Query("keyword"),
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// PostCreate handles POST /admin/api/org/post/create.
func (h *PostHandler) PostCreate(c *router.Context) {
	var in adminreq.PostSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), postSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// PostUpdate handles POST /admin/api/org/post/update.
func (h *PostHandler) PostUpdate(c *router.Context) {
	var in adminreq.PostSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), postSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// PostDelete handles POST /admin/api/org/post/delete.
func (h *PostHandler) PostDelete(c *router.Context) {
	var in adminreq.PostDeleteRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Delete(c.Request.Context(), c.Identity(), in.ID.Uint64()); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func postSaveInput(in adminreq.PostSaveRequest) postsvc.SaveInput {
	return postsvc.SaveInput{
		ID:     in.ID.Uint64(),
		Code:   in.Code,
		Name:   in.Name,
		Sort:   in.Sort,
		Status: in.Status,
		Remark: in.Remark,
	}
}
