package backup_web

import (
	"github.com/funtimecoding/soil/pkg/relational/backup_web/backup_page"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"net/http"
)

func (s *Server) open(
	w http.ResponseWriter,
	r *http.Request,
) {
	v, e := s.summary(r.Context(), r.URL.Query().Get(constant.InstanceField))

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	s.view.RenderFragment(w, backup_page.Detail(v, s.backups.RestoreTargets()))
}
