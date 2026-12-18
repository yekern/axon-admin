package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminRoleRepository wraps database.Repository for models.AdminRole.
// Generate the model first (`make model AdminRole`) so the type exists.
type AdminRoleRepository struct {
	*database.Repository[models.AdminRole]
}

// NewAdminRoleRepository constructs AdminRoleRepository over the default DB connection.
func NewAdminRoleRepository(app *axon.Application) *AdminRoleRepository {
	return &AdminRoleRepository{Repository: database.NewRepository[models.AdminRole](app.DB())}
}
