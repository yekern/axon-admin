package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SmsLogRepository wraps database.Repository for models.SmsLog.
// Generate the model first (`make model SmsLog`) so the type exists.
type SmsLogRepository struct {
	*database.Repository[models.SmsLog]
}

// NewSmsLogRepository constructs SmsLogRepository over the default DB connection.
func NewSmsLogRepository(app *axon.Application) *SmsLogRepository {
	return &SmsLogRepository{Repository: database.NewRepository[models.SmsLog](app.DB())}
}
