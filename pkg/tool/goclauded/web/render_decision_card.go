package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"net/http"
)

func (s *Server) renderDecisionCard(
	w http.ResponseWriter,
	q *http.Request,
	identifier uint,
) {
	d, e := s.decisions.Decision(q.Context(), identifier)

	if e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	s.view.RenderFragment(w, decision_page.Card(d))
}
