package admin

import (
	"strconv"

	"github.com/yekern/axon/router"

	adminreq "axon-admin/internal/requests/admin"
	storagesvc "axon-admin/internal/services/storage"
)

// StorageChannelHandler 处理存储渠道管理接口。
type StorageChannelHandler struct {
	service *storagesvc.Service
}

// NewStorageChannelHandler constructs StorageChannelHandler.
func NewStorageChannelHandler(service *storagesvc.Service) *StorageChannelHandler {
	return &StorageChannelHandler{service: service}
}

// List handles GET /admin/api/storage/channel/list.
func (h *StorageChannelHandler) List(c *router.Context) {
	res, err := h.service.List(c.Request.Context(), c.Identity())
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Create handles POST /admin/api/storage/channel/create.
func (h *StorageChannelHandler) Create(c *router.Context) {
	var in adminreq.StorageChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Create(c.Request.Context(), c.Identity(), storageChannelSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Update handles POST /admin/api/storage/channel/update.
func (h *StorageChannelHandler) Update(c *router.Context) {
	var in adminreq.StorageChannelSaveRequest
	if !in.Bind(c) {
		return
	}
	res, err := h.service.Update(c.Request.Context(), c.Identity(), storageChannelSaveInput(in))
	if err != nil {
		c.Fail(err)
		return
	}
	c.Success(res)
}

// Delete handles POST /admin/api/storage/channel/delete?id=.
func (h *StorageChannelHandler) Delete(c *router.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Identity(), c.Query("id")); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// SetDefault handles POST /admin/api/storage/channel/set-default.
func (h *StorageChannelHandler) SetDefault(c *router.Context) {
	var in adminreq.StorageChannelIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.SetDefault(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

// Test handles POST /admin/api/storage/channel/test.
func (h *StorageChannelHandler) Test(c *router.Context) {
	var in adminreq.StorageChannelIDRequest
	if !in.Bind(c) {
		return
	}
	if err := h.service.Test(c.Request.Context(), c.Identity(), strconv.FormatUint(in.ID.Uint64(), 10)); err != nil {
		c.Fail(err)
		return
	}
	c.Success(nil)
}

func storageChannelSaveInput(in adminreq.StorageChannelSaveRequest) storagesvc.SaveInput {
	return storagesvc.SaveInput{
		ID:            in.ID.Uint64(),
		Name:          in.Name,
		Driver:        in.Driver,
		BaseURL:       in.BaseURL,
		Endpoint:      in.Endpoint,
		Region:        in.Region,
		AccessKey:     in.AccessKey,
		SecretKey:     in.SecretKey,
		Bucket:        in.Bucket,
		PrivateBucket: in.PrivateBucket,
		IsDefault:     in.IsDefault,
		Status:        in.Status,
		Remark:        in.Remark,
	}
}
