package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/component"
	"net/http"
)

func (s *Server) requestReport(
	w http.ResponseWriter,
	r *http.Request,
) {
	identifier, e := raidIdentifier(r)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if f := s.service.RequestReport(r.Context(), identifier); f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	http.Redirect(w, r, component.RaidPath(identifier), http.StatusSeeOther)
}
