package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SmsChannelRepository wraps database.Repository for models.SmsChannel.
// Generate the model first (`make model SmsChannel`) so the type exists.
type SmsChannelRepository struct {
	*database.Repository[models.SmsChannel]
}

// NewSmsChannelRepository constructs SmsChannelRepository over the default DB connection.
func NewSmsChannelRepository(app *axon.Application) *SmsChannelRepository {
	return &SmsChannelRepository{Repository: database.NewRepository[models.SmsChannel](app.DB())}
}
