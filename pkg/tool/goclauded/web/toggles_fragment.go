package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/session_page"
	"net/http"
)

func (s *Server) togglesFragment(
	w http.ResponseWriter,
	q *http.Request,
	identifier string,
	refused error,
) {
	setting, e := s.cruise.Setting(q.Context(), identifier)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	labels, f := s.label.Labels(q.Context(), identifier)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	alert := ""

	if refused != nil {
		alert = refused.Error()
	}

	s.view.RenderFragment(
		w,
		session_page.RosterToggles(
			identifier,
			s.cruise.Grace(setting) > 0,
			labels,
			alert,
		),
	)
}
