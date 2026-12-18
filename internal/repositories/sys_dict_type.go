package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysDictTypeRepository wraps database.Repository for models.SysDictType.
// Generate the model first (`make model SysDictType`) so the type exists.
type SysDictTypeRepository struct {
	*database.Repository[models.SysDictType]
}

// NewSysDictTypeRepository constructs SysDictTypeRepository over the default DB connection.
func NewSysDictTypeRepository(app *axon.Application) *SysDictTypeRepository {
	return &SysDictTypeRepository{Repository: database.NewRepository[models.SysDictType](app.DB())}
}
