package backup_web

import (
	"github.com/funtimecoding/soil/pkg/face"
	relational "github.com/funtimecoding/soil/pkg/relational/face"
	"github.com/funtimecoding/soil/pkg/web/view"
)

type Server struct {
	backups  relational.BackupService
	view     *view.View
	reporter face.Reporter
}
