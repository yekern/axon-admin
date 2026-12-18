package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// EmailLogRepository wraps database.Repository for models.EmailLog.
// Generate the model first (`make model EmailLog`) so the type exists.
type EmailLogRepository struct {
	*database.Repository[models.EmailLog]
}

// NewEmailLogRepository constructs EmailLogRepository over the default DB connection.
func NewEmailLogRepository(app *axon.Application) *EmailLogRepository {
	return &EmailLogRepository{Repository: database.NewRepository[models.EmailLog](app.DB())}
}
