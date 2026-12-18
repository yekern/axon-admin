package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminCronLogRepository wraps database.Repository for models.AdminCronLog.
// Generate the model first (`make model AdminCronLog`) so the type exists.
type AdminCronLogRepository struct {
	*database.Repository[models.AdminCronLog]
}

// NewAdminCronLogRepository constructs AdminCronLogRepository over the default DB connection.
func NewAdminCronLogRepository(app *axon.Application) *AdminCronLogRepository {
	return &AdminCronLogRepository{Repository: database.NewRepository[models.AdminCronLog](app.DB())}
}
