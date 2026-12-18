package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserTotpRecoveryRepository wraps database.Repository for models.AdminUserTotpRecovery.
// Generate the model first (`make model AdminUserTotpRecovery`) so the type exists.
type AdminUserTotpRecoveryRepository struct {
	*database.Repository[models.AdminUserTotpRecovery]
}

// NewAdminUserTotpRecoveryRepository constructs AdminUserTotpRecoveryRepository over the default DB connection.
func NewAdminUserTotpRecoveryRepository(app *axon.Application) *AdminUserTotpRecoveryRepository {
	return &AdminUserTotpRecoveryRepository{Repository: database.NewRepository[models.AdminUserTotpRecovery](app.DB())}
}
