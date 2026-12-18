package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// AdminAuditLogRepository wraps database.Repository for models.AdminAuditLog.
// Generate the model first (`make model AdminAuditLog`) so the type exists.
type AdminAuditLogRepository struct {
	*database.Repository[models.AdminAuditLog]
}

// NewAdminAuditLogRepository constructs AdminAuditLogRepository over the default DB connection.
func NewAdminAuditLogRepository(app *axon.Application) *AdminAuditLogRepository {
	return &AdminAuditLogRepository{Repository: database.NewRepository[models.AdminAuditLog](app.DB())}
}
