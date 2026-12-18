package admin

import "github.com/yekern/axon/router"

// DictTypeSaveRequest 是 dict/type/create 与 dict/type/update 共用请求 DTO。
type DictTypeSaveRequest struct {
	ID       FlexID            `json:"id"`
	TypeKey  string            `json:"type_key" validate:"required,max=64"`
	Name     string            `json:"name" validate:"required,max=64"`
	NameI18n map[string]string `json:"name_i18n"`
	Remark   string            `json:"remark" validate:"max=255"`
	Status   string            `json:"status" validate:"omitempty,oneof=Y N"`
}

// Bind binds the current request into r and validates it.
func (r *DictTypeSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// DictItemSaveRequest 是 dict/item/create 与 dict/item/update 共用请求 DTO。
type DictItemSaveRequest struct {
	ID        FlexID            `json:"id"`
	DictType  string            `json:"dict_type" validate:"required,max=64"`
	Label     string            `json:"label" validate:"required,max=64"`
	LabelI18n map[string]string `json:"label_i18n"`
	ItemValue string            `json:"item_value" validate:"required,max=64"`
	Sort      int               `json:"sort" validate:"gte=0,lte=99999"`
	Status    string            `json:"status" validate:"omitempty,oneof=Y N"`
	Remark    string            `json:"remark" validate:"max=255"`
}

// Bind binds the current request into r and validates it.
func (r *DictItemSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }

// DictIDRequest 是字典类型/条目删除请求体。
type DictIDRequest struct {
	ID FlexID `json:"id" validate:"required"`
}

// Bind binds the current request into r and validates it.
func (r *DictIDRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
