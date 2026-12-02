package backup_web

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/web/route"
	"net/http"
)

func (s *Server) Mount(register func(string, http.HandlerFunc)) {
	register(route.Get(constant.BackupsPattern), s.overview)
	register(route.Get(constant.BackupOpenPath), s.open)
	register(route.Get(constant.BackupShutPath), s.shut)
	register(route.Post(constant.BackupCreatePath), s.create)
	register(route.Post(constant.BackupDeletePath), s.remove)
	register(route.Post(constant.BackupRestorePath), s.restore)
}
