package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"net/http"
)

func (s *Server) reply(
	w http.ResponseWriter,
	q *http.Request,
) {
	x := context.WithoutCancel(q.Context())
	d, okay := s.decisionIdentifier(x, w, q)

	if !okay {
		return
	}

	alert := ""

	if content := q.FormValue(constant.ContentParameter); content != "" {
		if _, e := s.decisions.Reply(x, d.Identifier, content); e != nil {
			alert = e.Error()
		}
	}

	updated, f := s.decisions.Decision(q.Context(), d.Identifier)

	if f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	s.view.RenderFragment(w, decision_page.Hero(updated, "", alert))
}
