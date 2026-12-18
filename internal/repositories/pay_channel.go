package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// PayChannelRepository wraps database.Repository for models.PayChannel.
// Generate the model first (`make model PayChannel`) so the type exists.
type PayChannelRepository struct {
	*database.Repository[models.PayChannel]
}

// NewPayChannelRepository constructs PayChannelRepository over the default DB connection.
func NewPayChannelRepository(app *axon.Application) *PayChannelRepository {
	return &PayChannelRepository{Repository: database.NewRepository[models.PayChannel](app.DB())}
}
