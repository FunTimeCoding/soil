package backup_web

import (
	"github.com/funtimecoding/soil/pkg/face"
	relational "github.com/funtimecoding/soil/pkg/relational/face"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	b relational.BackupService,
	v *view.View,
	r face.Reporter,
) *Server {
	return &Server{backups: b, view: v, reporter: r}
}
