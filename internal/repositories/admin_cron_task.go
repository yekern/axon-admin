package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminCronTaskRepository wraps database.Repository for models.AdminCronTask.
// Generate the model first (`make model AdminCronTask`) so the type exists.
type AdminCronTaskRepository struct {
	*database.Repository[models.AdminCronTask]
}

// NewAdminCronTaskRepository constructs AdminCronTaskRepository over the default DB connection.
func NewAdminCronTaskRepository(app *axon.Application) *AdminCronTaskRepository {
	return &AdminCronTaskRepository{Repository: database.NewRepository[models.AdminCronTask](app.DB())}
}
