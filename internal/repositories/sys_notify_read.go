package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysNotifyReadRepository wraps database.Repository for models.SysNotifyRead.
// Generate the model first (`make model SysNotifyRead`) so the type exists.
type SysNotifyReadRepository struct {
	*database.Repository[models.SysNotifyRead]
}

// NewSysNotifyReadRepository constructs SysNotifyReadRepository over the default DB connection.
func NewSysNotifyReadRepository(app *axon.Application) *SysNotifyReadRepository {
	return &SysNotifyReadRepository{Repository: database.NewRepository[models.SysNotifyRead](app.DB())}
}
