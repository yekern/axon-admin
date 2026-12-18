package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserRepository wraps database.Repository for models.AdminUser.
// Generate the model first (`make model AdminUser`) so the type exists.
type AdminUserRepository struct {
	*database.Repository[models.AdminUser]
}

// NewAdminUserRepository constructs AdminUserRepository over the default DB connection.
func NewAdminUserRepository(app *axon.Application) *AdminUserRepository {
	return &AdminUserRepository{Repository: database.NewRepository[models.AdminUser](app.DB())}
}
