package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserPostRepository wraps database.Repository for models.AdminUserPost.
// Generate the model first (`make model AdminUserPost`) so the type exists.
type AdminUserPostRepository struct {
	*database.Repository[models.AdminUserPost]
}

// NewAdminUserPostRepository constructs AdminUserPostRepository over the default DB connection.
func NewAdminUserPostRepository(app *axon.Application) *AdminUserPostRepository {
	return &AdminUserPostRepository{Repository: database.NewRepository[models.AdminUserPost](app.DB())}
}
