// Package dict 实现数据字典类型/条目管理、导入模板与 xlsx 批量导入。
package dict

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
)

// Service 负责字典类型/条目与导入导出。
type Service struct {
	app   *axon.Application
	types *repositories.SysDictTypeRepository
	items *repositories.SysDictItemRepository
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:   app,
		types: repositories.NewSysDictTypeRepository(app),
		items: repositories.NewSysDictItemRepository(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) *axonhttp.Error {
	_, aerr := rbac.AccessFor(ctx, s.types.DB(), s.app.Cache(), identity)
	return aerr
}

func marshalI18n(in map[string]string) (string, error) {
	if len(in) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func parseI18n(raw string) map[string]string {
	out := map[string]string{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[string]string{}
	}
	if out == nil {
		return map[string]string{}
	}
	return out
}
