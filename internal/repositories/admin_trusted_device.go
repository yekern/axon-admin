package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminTrustedDeviceRepository wraps database.Repository for models.AdminTrustedDevice.
// Generate the model first (`make model AdminTrustedDevice`) so the type exists.
type AdminTrustedDeviceRepository struct {
	*database.Repository[models.AdminTrustedDevice]
}

// NewAdminTrustedDeviceRepository constructs AdminTrustedDeviceRepository over the default DB connection.
func NewAdminTrustedDeviceRepository(app *axon.Application) *AdminTrustedDeviceRepository {
	return &AdminTrustedDeviceRepository{Repository: database.NewRepository[models.AdminTrustedDevice](app.DB())}
}
