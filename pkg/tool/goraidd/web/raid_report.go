package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/raid_page"
	"net/http"
)

func (s *Server) raidReport(
	w http.ResponseWriter,
	r *http.Request,
) {
	identifier, e := raidIdentifier(r)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	v, f := s.service.Raid(r.Context(), identifier)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	report, g := s.service.RaidReport(r.Context(), v)

	if g != nil {
		s.view.Answer(w, r, s.reporter, g)

		return
	}

	s.view.RenderFragment(w, raid_page.Report(v, report))
}
