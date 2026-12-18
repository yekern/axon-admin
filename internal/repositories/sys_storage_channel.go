package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysStorageChannelRepository wraps database.Repository for models.SysStorageChannel.
// Generate the model first (`make model SysStorageChannel`) so the type exists.
type SysStorageChannelRepository struct {
	*database.Repository[models.SysStorageChannel]
}

// NewSysStorageChannelRepository constructs SysStorageChannelRepository over the default DB connection.
func NewSysStorageChannelRepository(app *axon.Application) *SysStorageChannelRepository {
	return &SysStorageChannelRepository{Repository: database.NewRepository[models.SysStorageChannel](app.DB())}
}
