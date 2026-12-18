// Package monitor 提供运行信息、Redis 缓存、MySQL 慢查询与系统日志运维接口。
package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/repositories"
	"axon-admin/internal/services/rbac"
)

// Service 提供监控域业务逻辑。
type Service struct {
	app       *axon.Application
	users     *repositories.AdminUserRepository
	startedAt time.Time
	mu        sync.Mutex
	trend     []TrendPoint
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	primeCPUSamplers()
	return &Service{
		app:       app,
		users:     repositories.NewAdminUserRepository(app),
		startedAt: time.Now(),
		trend:     make([]TrendPoint, 0, 60),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
}
