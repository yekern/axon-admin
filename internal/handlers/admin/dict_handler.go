package admin

import (
	"io"
	"net/http"
	"net/url"

	"github.com/yekern/axon/database"
	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	dictsvc "axon-admin/internal/services/dict"
	"axon-admin/internal/shared"
)

// DictHandler 处理数据字典类型/条目与导入导出接口。
type DictHandler struct {
	service *dictsvc.Service
}

// NewDictHandler constructs DictHandler.
func NewDictHandler(service *dictsvc.Service) *DictHandler {
	return &DictHandler{service: service}
}

// TypeList handles GET /admin/api/dict/type/list.
func (h *DictHandler) TypeList(c *router.Context) {
	res, err := h.service.TypeList(c.Request.Context(), c.Identity(), dictsvc.TypeQuery{
		Query:   database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		Keyword: c.Query("keyword"),
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// TypeAll handles GET /admin/api/dict/type/all.
func (h *DictHandler) TypeAll(c *router.Context) {
	res, err := h.service.TypeAll(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TypeCreate handles POST /admin/api/dict/type/create.
func (h *DictHandler) TypeCreate(c *router.Context) {
	var in adminreq.DictTypeSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TypeCreate(c.Request.Context(), c.Identity(), dictTypeInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TypeUpdate handles POST /admin/api/dict/type/update.
func (h *DictHandler) TypeUpdate(c *router.Context) {
	var in adminreq.DictTypeSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.TypeUpdate(c.Request.Context(), c.Identity(), dictTypeInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// TypeDelete handles POST /admin/api/dict/type/delete.
func (h *DictHandler) TypeDelete(c *router.Context) {
	var in adminreq.DictIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.TypeDelete(c.Request.Context(), c.Identity(), in.ID.Uint64()); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// ItemList handles GET /admin/api/dict/item/list.
func (h *DictHandler) ItemList(c *router.Context) {
	res, err := h.service.ItemList(c.Request.Context(), c.Identity(), dictsvc.ItemQuery{
		Query:    database.Query{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)},
		DictType: c.Query("dict_type"),
		Keyword:  c.Query("keyword"),
		Status:   c.Query("status"),
	})
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res.Items, c.Paginate(res.Page, res.PageSize, res.Total))
}

// ItemCreate handles POST /admin/api/dict/item/create.
func (h *DictHandler) ItemCreate(c *router.Context) {
	var in adminreq.DictItemSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ItemCreate(c.Request.Context(), c.Identity(), dictItemInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ItemUpdate handles POST /admin/api/dict/item/update.
func (h *DictHandler) ItemUpdate(c *router.Context) {
	var in adminreq.DictItemSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.ItemUpdate(c.Request.Context(), c.Identity(), dictItemInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// ItemDelete handles POST /admin/api/dict/item/delete.
func (h *DictHandler) ItemDelete(c *router.Context) {
	var in adminreq.DictIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.ItemDelete(c.Request.Context(), c.Identity(), in.ID.Uint64()); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// ItemTemplate handles GET /admin/api/dict/item/template.
func (h *DictHandler) ItemTemplate(c *router.Context) {
	data, filename, err := h.service.Template(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="dict-template.xlsx"; filename*=UTF-8''`+url.PathEscape(filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// ItemImport handles POST /admin/api/dict/item/import (multipart: file + dict_type).
func (h *DictHandler) ItemImport(c *router.Context) {
	header, err := c.FormFile("file")
	if err != nil || header == nil {
		c.Fail(shared.BadRequest("请选择要导入的 xlsx 文件"))
		return
	}
	if header.Size > 5*1024*1024 {
		c.Fail(shared.BadRequest("导入文件不能超过 5MB"))
		return
	}
	f, err := header.Open()
	if err != nil {
		c.Fail(shared.BadRequest("无法读取上传文件"))
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 5*1024*1024+1))
	if err != nil {
		c.Fail(shared.BadRequest("无法读取上传文件"))
		return
	}
	res, aerr := h.service.Import(c.Request.Context(), c.Identity(), c.PostForm("dict_type"), data)
	if aerr != nil {
		c.Fail(aerr)
		return
	}
	c.Success(res)
}

func dictTypeInput(in adminreq.DictTypeSaveRequest) dictsvc.TypeInput {
	return dictsvc.TypeInput{
		ID:       in.ID.Uint64(),
		TypeKey:  in.TypeKey,
		Name:     in.Name,
		NameI18n: in.NameI18n,
		Remark:   in.Remark,
		Status:   in.Status,
	}
}

func dictItemInput(in adminreq.DictItemSaveRequest) dictsvc.ItemInput {
	return dictsvc.ItemInput{
		ID:        in.ID.Uint64(),
		DictType:  in.DictType,
		Label:     in.Label,
		LabelI18n: in.LabelI18n,
		ItemValue: in.ItemValue,
		Sort:      in.Sort,
		Status:    in.Status,
		Remark:    in.Remark,
	}
}
