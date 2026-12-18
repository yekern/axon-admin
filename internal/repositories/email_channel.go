package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// EmailChannelRepository wraps database.Repository for models.EmailChannel.
// Generate the model first (`make model EmailChannel`) so the type exists.
type EmailChannelRepository struct {
	*database.Repository[models.EmailChannel]
}

// NewEmailChannelRepository constructs EmailChannelRepository over the default DB connection.
func NewEmailChannelRepository(app *axon.Application) *EmailChannelRepository {
	return &EmailChannelRepository{Repository: database.NewRepository[models.EmailChannel](app.DB())}
}
