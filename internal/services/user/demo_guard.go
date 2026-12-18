package user

import (
	"context"
	"strings"

	axonhttp "github.com/yekern/axon/http"

	appconfig "axon-admin/config"
	"axon-admin/internal/models"
	"axon-admin/internal/shared"
)

func (s *Service) demoProtected() bool {
	return appconfig.ProtectEnabled(s.app)
}

// guardDemoAccount prevents mutating seeded demo accounts while protection is on.
func (s *Service) guardDemoAccount(ctx context.Context, target *models.AdminUser) *axonhttp.Error {
	if !s.demoProtected() || target == nil {
		return nil
	}
	isDemo, err := s.isDemoAccount(ctx, target.ID)
	if err != nil {
		return shared.Internal(err)
	}
	if isDemo {
		return shared.BadRequest("演示环境禁止修改演示账号")
	}
	return nil
}

// isDemoAccount reports whether the user holds any demo_* role seeded for the demo branch.
func (s *Service) isDemoAccount(ctx context.Context, userID uint64) (bool, error) {
	var codes []string
	err := s.users.DB().WithContext(ctx).
		Table("admin_user_role").
		Joins("JOIN admin_role ON admin_role.id = admin_user_role.role_id").
		Where("admin_user_role.user_id = ? AND admin_role.deleted_at IS NULL", userID).
		Pluck("admin_role.code", &codes).Error
	if err != nil {
		return false, err
	}
	for _, code := range codes {
		if strings.HasPrefix(code, "demo_") {
			return true, nil
		}
	}
	return false, nil
}
