package web

import (
	"github.com/funtimecoding/soil/pkg/relational/backup_web"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	backup *backup_web.Server
	view   *view.View
}
