package admin

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/yekern/axon/router"
)

// FlexID 接受字符串、数字或 null 形式的 ID，空串/null 归一为 0。
type FlexID uint64

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexID) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if s[0] == '"' {
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		s = strings.TrimSpace(str)
		if s == "" {
			*f = 0
			return nil
		}
	}
	v, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return err
	}
	*f = FlexID(v)
	return nil
}

// Uint64 returns the numeric ID value.
func (f FlexID) Uint64() uint64 { return uint64(f) }

// MenuSaveRequest 是 menu/create 与 menu/update 共用的请求 DTO。
type MenuSaveRequest struct {
	ID         FlexID            `json:"id"`
	Pid        FlexID            `json:"pid"`
	Name       string            `json:"name" validate:"required,max=64"`
	Title      string            `json:"title" validate:"required,max=64"`
	TitleI18n  map[string]string `json:"title_i18n"`
	Type       int               `json:"type" validate:"oneof=0 1 2"`
	Icon       string            `json:"icon" validate:"omitempty,max=128"`
	Path       string            `json:"path" validate:"omitempty,max=255"`
	Component  string            `json:"component" validate:"omitempty,max=255"`
	Permission string            `json:"permission" validate:"omitempty,max=128"`
	Sort       int               `json:"sort" validate:"gte=0,lte=999"`
	IsVisible  string            `json:"is_visible" validate:"omitempty,oneof=Y N"`
	Status     string            `json:"status" validate:"omitempty,oneof=Y N"`
}

// Bind binds the current request into r and validates it.
func (r *MenuSaveRequest) Bind(c *router.Context) bool { return c.BindAndValidate(r) }
