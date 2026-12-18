package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminPostRepository wraps database.Repository for models.AdminPost.
// Generate the model first (`make model AdminPost`) so the type exists.
type AdminPostRepository struct {
	*database.Repository[models.AdminPost]
}

// NewAdminPostRepository constructs AdminPostRepository over the default DB connection.
func NewAdminPostRepository(app *axon.Application) *AdminPostRepository {
	return &AdminPostRepository{Repository: database.NewRepository[models.AdminPost](app.DB())}
}
