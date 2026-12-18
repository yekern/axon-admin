package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserRoleRepository wraps database.Repository for models.AdminUserRole.
// Generate the model first (`make model AdminUserRole`) so the type exists.
type AdminUserRoleRepository struct {
	*database.Repository[models.AdminUserRole]
}

// NewAdminUserRoleRepository constructs AdminUserRoleRepository over the default DB connection.
func NewAdminUserRoleRepository(app *axon.Application) *AdminUserRoleRepository {
	return &AdminUserRoleRepository{Repository: database.NewRepository[models.AdminUserRole](app.DB())}
}
