package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserTotpRepository wraps database.Repository for models.AdminUserTotp.
// Generate the model first (`make model AdminUserTotp`) so the type exists.
type AdminUserTotpRepository struct {
	*database.Repository[models.AdminUserTotp]
}

// NewAdminUserTotpRepository constructs AdminUserTotpRepository over the default DB connection.
func NewAdminUserTotpRepository(app *axon.Application) *AdminUserTotpRepository {
	return &AdminUserTotpRepository{Repository: database.NewRepository[models.AdminUserTotp](app.DB())}
}
