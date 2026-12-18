package repositories

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

// SysAttachmentRepository wraps database.Repository for models.SysAttachment.
// Generate the model first (`make model SysAttachment`) so the type exists.
type SysAttachmentRepository struct {
	*database.Repository[models.SysAttachment]
}

// NewSysAttachmentRepository constructs SysAttachmentRepository over the default DB connection.
func NewSysAttachmentRepository(app *axon.Application) *SysAttachmentRepository {
	return &SysAttachmentRepository{Repository: database.NewRepository[models.SysAttachment](app.DB())}
}
