package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysNotifyRepository wraps database.Repository for models.SysNotify.
// Generate the model first (`make model SysNotify`) so the type exists.
type SysNotifyRepository struct {
	*database.Repository[models.SysNotify]
}

// NewSysNotifyRepository constructs SysNotifyRepository over the default DB connection.
func NewSysNotifyRepository(app *axon.Application) *SysNotifyRepository {
	return &SysNotifyRepository{Repository: database.NewRepository[models.SysNotify](app.DB())}
}
