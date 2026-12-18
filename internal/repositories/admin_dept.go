package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminDeptRepository wraps database.Repository for models.AdminDept.
// Generate the model first (`make model AdminDept`) so the type exists.
type AdminDeptRepository struct {
	*database.Repository[models.AdminDept]
}

// NewAdminDeptRepository constructs AdminDeptRepository over the default DB connection.
func NewAdminDeptRepository(app *axon.Application) *AdminDeptRepository {
	return &AdminDeptRepository{Repository: database.NewRepository[models.AdminDept](app.DB())}
}
