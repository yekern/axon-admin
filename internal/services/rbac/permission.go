package rbac

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	"github.com/yekern/axon/auth"
	"github.com/yekern/axon/support"
)

// PermissionService 把公用 models/repositories 中的 admin_user/admin_role/
// admin_menu 角色与按钮权限解析成 Axon RBAC 权限码。它通过
// bootstrap.Options.Authorizer 注入（Provider 阶段不能替换核心依赖），Bind
// 由 Provider 执行以绑定应用 DB 与缓存。
type PermissionService struct {
	mu sync.RWMutex
	db *gorm.DB
	az *auth.RBACAuthorizer
}

var _ auth.ContextAuthorizer = (*PermissionService)(nil)

// NewPermissionService constructs PermissionService.
func NewPermissionService() *PermissionService {
	s := &PermissionService{}
	s.az = auth.NewRBACAuthorizer(nil, s.resolvePermissions, 0, 5*time.Minute)
	return s
}

// Bind wires the Application DB/cache into the permission service.
func (s *PermissionService) Bind(app *axon.Application) error {
	if app == nil {
		return errors.New("admin permission: nil application")
	}
	s.mu.Lock()
	s.db = app.DB()
	s.mu.Unlock()
	if c := app.Cache(); c != nil {
		s.az.SetCache(c)
	}
	return nil
}

// Check implements auth.Authorizer.
func (s *PermissionService) Check(id *support.Identity, required []string) bool {
	return s.az.Check(id, required)
}

// CheckContext implements auth.ContextAuthorizer.
func (s *PermissionService) CheckContext(ctx context.Context, id *support.Identity, required []string) (bool, error) {
	return s.az.CheckContext(ctx, id, required)
}

// InvalidateAll clears cached permissions after menu/role writes.
func (s *PermissionService) InvalidateAll() error {
	return s.az.InvalidateAll()
}

func (s *PermissionService) resolvePermissions(ctx context.Context, id *support.Identity) ([]string, error) {
	if id == nil {
		return nil, nil
	}
	uid, err := strconv.ParseUint(id.UserID, 10, 64)
	if err != nil {
		return nil, nil
	}
	s.mu.RLock()
	db := s.db
	s.mu.RUnlock()
	if db == nil {
		return nil, errors.New("admin permission: database not bound")
	}
	access, err := LoadAccess(ctx, db, uid)
	if err != nil {
		if errors.Is(err, ErrUserDisabled) || errors.Is(err, ErrUserExpired) || errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if access.IsSuper {
		return []string{"*"}, nil
	}
	_, perms := access.API()
	return perms, nil
}
