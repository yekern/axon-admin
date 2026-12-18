package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminRoleMenuRepository wraps database.Repository for models.AdminRoleMenu.
// Generate the model first (`make model AdminRoleMenu`) so the type exists.
type AdminRoleMenuRepository struct {
	*database.Repository[models.AdminRoleMenu]
}

// NewAdminRoleMenuRepository constructs AdminRoleMenuRepository over the default DB connection.
func NewAdminRoleMenuRepository(app *axon.Application) *AdminRoleMenuRepository {
	return &AdminRoleMenuRepository{Repository: database.NewRepository[models.AdminRoleMenu](app.DB())}
}
