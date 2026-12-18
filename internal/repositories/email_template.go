package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// EmailTemplateRepository wraps database.Repository for models.EmailTemplate.
// Generate the model first (`make model EmailTemplate`) so the type exists.
type EmailTemplateRepository struct {
	*database.Repository[models.EmailTemplate]
}

// NewEmailTemplateRepository constructs EmailTemplateRepository over the default DB connection.
func NewEmailTemplateRepository(app *axon.Application) *EmailTemplateRepository {
	return &EmailTemplateRepository{Repository: database.NewRepository[models.EmailTemplate](app.DB())}
}
