package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminMenuRepository wraps database.Repository for models.AdminMenu.
// Generate the model first (`make model AdminMenu`) so the type exists.
type AdminMenuRepository struct {
	*database.Repository[models.AdminMenu]
}

// NewAdminMenuRepository constructs AdminMenuRepository over the default DB connection.
func NewAdminMenuRepository(app *axon.Application) *AdminMenuRepository {
	return &AdminMenuRepository{Repository: database.NewRepository[models.AdminMenu](app.DB())}
}
