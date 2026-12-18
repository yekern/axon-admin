package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminRoleDeptRepository wraps database.Repository for models.AdminRoleDept.
// Generate the model first (`make model AdminRoleDept`) so the type exists.
type AdminRoleDeptRepository struct {
	*database.Repository[models.AdminRoleDept]
}

// NewAdminRoleDeptRepository constructs AdminRoleDeptRepository over the default DB connection.
func NewAdminRoleDeptRepository(app *axon.Application) *AdminRoleDeptRepository {
	return &AdminRoleDeptRepository{Repository: database.NewRepository[models.AdminRoleDept](app.DB())}
}
