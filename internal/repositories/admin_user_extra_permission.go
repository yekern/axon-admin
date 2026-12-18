package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserExtraPermissionRepository wraps database.Repository for models.AdminUserExtraPermission.
// Generate the model first (`make model AdminUserExtraPermission`) so the type exists.
type AdminUserExtraPermissionRepository struct {
	*database.Repository[models.AdminUserExtraPermission]
}

// NewAdminUserExtraPermissionRepository constructs AdminUserExtraPermissionRepository over the default DB connection.
func NewAdminUserExtraPermissionRepository(app *axon.Application) *AdminUserExtraPermissionRepository {
	return &AdminUserExtraPermissionRepository{Repository: database.NewRepository[models.AdminUserExtraPermission](app.DB())}
}
