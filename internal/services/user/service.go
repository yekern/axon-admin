// Package user 实现管理后台端的用户管理、会话踢下线与临时按钮权限业务逻辑。
package user

import (
	"context"
	"strconv"

	"gorm.io/gorm"

	"github.com/yekern/axon"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/logger"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/repositories"
	authsvc "axon-admin/internal/services/auth"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/services/sysconfig"
	"axon-admin/internal/shared"
)

// Service 负责用户管理与临时权限。
type Service struct {
	app   *axon.Application
	users *repositories.AdminUserRepository
	sys   *sysconfig.Service
}

// NewService 构造 Service。
func NewService(app *axon.Application) *Service {
	return &Service{
		app:   app,
		users: repositories.NewAdminUserRepository(app),
		sys:   sysconfig.NewService(app),
	}
}

func (s *Service) access(ctx context.Context, identity *support.Identity) (*rbac.Access, *axonhttp.Error) {
	return rbac.AccessFor(ctx, s.users.DB(), s.app.Cache(), identity)
}

func (s *Service) ensureUsernameUnique(ctx context.Context, username string, excludeID uint64) *axonhttp.Error {
	db := s.users.DB().WithContext(ctx).Unscoped().Model(&models.AdminUser{}).Where("username = ?", username)
	if excludeID != 0 {
		db = db.Where("id <> ?", excludeID)
	}
	var count int64
	if err := db.Count(&count).Error; err != nil {
		return shared.Internal(err)
	}
	if count > 0 {
		return shared.BadRequest("用户名已存在")
	}
	return nil
}

func (s *Service) validateRefs(ctx context.Context, in SaveInput) *axonhttp.Error {
	if len(in.DeptIDs) > 0 {
		var count int64
		if err := s.users.DB().WithContext(ctx).Model(&models.AdminDept{}).Where("id IN ?", in.DeptIDs).Count(&count).Error; err != nil {
			return shared.Internal(err)
		}
		if count != int64(len(in.DeptIDs)) {
			return shared.BadRequest("部门不存在")
		}
	}
	if len(in.PostIDs) > 0 {
		var count int64
		if err := s.users.DB().WithContext(ctx).Model(&models.AdminPost{}).Where("id IN ?", in.PostIDs).Count(&count).Error; err != nil {
			return shared.Internal(err)
		}
		if count != int64(len(in.PostIDs)) {
			return shared.BadRequest("岗位不存在")
		}
	}
	if len(in.RoleIDs) > 0 {
		var count int64
		if err := s.users.DB().WithContext(ctx).Model(&models.AdminRole{}).Where("id IN ? AND status = ?", in.RoleIDs, models.AdminStatusEnabled).Count(&count).Error; err != nil {
			return shared.Internal(err)
		}
		if count != int64(len(in.RoleIDs)) {
			return shared.BadRequest("角色不存在或已停用")
		}
	}
	return nil
}

func replaceUserLinks(tx *gorm.DB, userID uint64, in SaveInput) error {
	if err := tx.Where("user_id = ?", userID).Delete(&models.AdminUserRole{}).Error; err != nil {
		return err
	}
	if err := tx.Where("user_id = ?", userID).Delete(&models.AdminUserDept{}).Error; err != nil {
		return err
	}
	if err := tx.Where("user_id = ?", userID).Delete(&models.AdminUserPost{}).Error; err != nil {
		return err
	}
	if len(in.RoleIDs) > 0 {
		links := make([]models.AdminUserRole, 0, len(in.RoleIDs))
		for _, roleID := range in.RoleIDs {
			links = append(links, models.AdminUserRole{UserId: userID, RoleId: roleID})
		}
		if err := tx.Create(&links).Error; err != nil {
			return err
		}
	}
	if len(in.DeptIDs) > 0 {
		links := make([]models.AdminUserDept, 0, len(in.DeptIDs))
		for idx, deptID := range in.DeptIDs {
			links = append(links, models.AdminUserDept{UserId: userID, DeptId: deptID, Sort: idx})
		}
		if err := tx.Create(&links).Error; err != nil {
			return err
		}
	}
	if len(in.PostIDs) > 0 {
		links := make([]models.AdminUserPost, 0, len(in.PostIDs))
		for _, postID := range in.PostIDs {
			links = append(links, models.AdminUserPost{UserId: userID, PostId: postID})
		}
		if err := tx.Create(&links).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) revokeSessions(ctx context.Context, userID string) {
	if s.app != nil && s.app.JWT() != nil {
		if mgr := s.app.JWT().Get(authsvc.GuardName); mgr != nil {
			if err := mgr.RevokeAll(userID); err != nil {
				logger.WithContext(ctx).Error("admin user: revoke sessions failed: " + err.Error())
			}
		}
	}
	rbac.ClearSession(ctx, s.app.Cache(), userID)
}

func (s *Service) invalidatePermissions(ctx context.Context) {
	if s == nil || s.app == nil {
		return
	}
	invalidator, ok := s.app.Authorizer().(interface{ InvalidateAll() error })
	if !ok {
		return
	}
	if err := invalidator.InvalidateAll(); err != nil {
		logger.WithContext(ctx).Error("admin user: invalidate permissions failed: " + err.Error())
	}
}

func menuPageTitle(menu *models.AdminMenu, byID map[uint64]*models.AdminMenu) string {
	if menu == nil {
		return ""
	}
	cur := menu
	for depth := 0; depth < 32 && cur != nil; depth++ {
		if cur.Type == models.AdminMenuTypeMenu || cur.Pid == 0 {
			return cur.Title
		}
		cur = byID[cur.Pid]
	}
	return menu.Title
}

func currentUserID(identity *support.Identity) uint64 {
	if identity == nil {
		return 0
	}
	id, err := strconv.ParseUint(identity.UserID, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func dedupeUint64(ids []uint64) []uint64 {
	seen := make(map[uint64]bool, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
