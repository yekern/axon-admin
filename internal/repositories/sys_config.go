package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysConfigRepository wraps database.Repository for models.SysConfig.
// Generate the model first (`make model SysConfig`) so the type exists.
type SysConfigRepository struct {
	*database.Repository[models.SysConfig]
}

// NewSysConfigRepository constructs SysConfigRepository over the default DB connection.
func NewSysConfigRepository(app *axon.Application) *SysConfigRepository {
	return &SysConfigRepository{Repository: database.NewRepository[models.SysConfig](app.DB())}
}
