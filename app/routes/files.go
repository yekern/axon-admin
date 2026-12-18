package routes

import (
	"github.com/yekern/axon"
	"github.com/yekern/axon/router"

	"axon-admin/internal/handlers/media"
	attachmentsvc "axon-admin/internal/services/attachment"
)

// RegisterFiles mounts public attachment file access and signed private file
// access. These routes are outside /admin/api and do not require JWT.
func RegisterFiles(r *router.Router, app *axon.Application) {
	h := media.NewFileHandler(attachmentsvc.NewService(app))
	r.GET("/storage/:id/:name", h.Public).Name("files.public")
	r.GET("/files/:id", h.Private).Name("files.private")
}
