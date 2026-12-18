package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SmsTemplateRepository wraps database.Repository for models.SmsTemplate.
// Generate the model first (`make model SmsTemplate`) so the type exists.
type SmsTemplateRepository struct {
	*database.Repository[models.SmsTemplate]
}

// NewSmsTemplateRepository constructs SmsTemplateRepository over the default DB connection.
func NewSmsTemplateRepository(app *axon.Application) *SmsTemplateRepository {
	return &SmsTemplateRepository{Repository: database.NewRepository[models.SmsTemplate](app.DB())}
}
