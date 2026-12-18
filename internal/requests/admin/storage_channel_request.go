package admin

import "github.com/yekern/axon/router"

// StorageChannelSaveRequest 是 storage/channel/create 与 update 共用请求 DTO。
type StorageChannelSaveRequest struct {
	ID            FlexID `json:"id"`
	Name          string `json:"name" validate:"required,max=64"`
	Driver        string `json:"driver" validate:"required,max=16"`
	BaseURL       string `json:"base_url" validate:"max=512"`
	Endpoint      string `json:"endpoint" validate:"max=512"`
	Region        string `json:"region" validate:"max=64"`
	AccessKey     string `json:"access_key" validate:"max=128"`
	SecretKey     string `json:"secret_key" validate:"max=512"`
	Bucket        string `json:"bucket" validate:"max=128"`
	PrivateBucket bool   `json:"private_bucket"`
	IsDefault     string `json:"is_default" validate:"omitempty,oneof=Y N"`
	Status        string `json:"status" validate:"omitempty,oneof=Y N"`
	Remark        string `json:"remark" validate:"max=255"`
}

// Bind binds and validates the request.
func (r *StorageChannelSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// StorageChannelIDRequest 是 set-default / test 请求体。
type StorageChannelIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds and validates the request.
func (r *StorageChannelIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
