package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysDictItemRepository wraps database.Repository for models.SysDictItem.
// Generate the model first (`make model SysDictItem`) so the type exists.
type SysDictItemRepository struct {
	*database.Repository[models.SysDictItem]
}

// NewSysDictItemRepository constructs SysDictItemRepository over the default DB connection.
func NewSysDictItemRepository(app *axon.Application) *SysDictItemRepository {
	return &SysDictItemRepository{Repository: database.NewRepository[models.SysDictItem](app.DB())}
}
