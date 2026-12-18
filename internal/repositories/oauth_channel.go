package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// OauthChannelRepository wraps database.Repository for models.OauthChannel.
// Generate the model first (`make model OauthChannel`) so the type exists.
type OauthChannelRepository struct {
	*database.Repository[models.OauthChannel]
}

// NewOauthChannelRepository constructs OauthChannelRepository over the default DB connection.
func NewOauthChannelRepository(app *axon.Application) *OauthChannelRepository {
	return &OauthChannelRepository{Repository: database.NewRepository[models.OauthChannel](app.DB())}
}
