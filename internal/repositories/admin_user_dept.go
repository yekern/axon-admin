package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminUserDeptRepository wraps database.Repository for models.AdminUserDept.
// Generate the model first (`make model AdminUserDept`) so the type exists.
type AdminUserDeptRepository struct {
	*database.Repository[models.AdminUserDept]
}

// NewAdminUserDeptRepository constructs AdminUserDeptRepository over the default DB connection.
func NewAdminUserDeptRepository(app *axon.Application) *AdminUserDeptRepository {
	return &AdminUserDeptRepository{Repository: database.NewRepository[models.AdminUserDept](app.DB())}
}
