package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/decision_page"
	"net/http"
)

func (s *Server) decide(
	w http.ResponseWriter,
	q *http.Request,
) {
	x := context.WithoutCancel(q.Context())
	d, okay := s.decisionIdentifier(x, w, q)

	if !okay {
		return
	}

	value := q.FormValue(constant.ValueParameter)

	if value == "" {
		s.view.RenderFragment(
			w,
			decision_page.Hero(d, "Write your input first.", ""),
		)

		return
	}

	if e := s.decisions.Decide(
		x,
		d.Identifier,
		constant.InputKind(q.FormValue(constant.KindParameter)),
		value,
	); e != nil {
		s.view.Answer(w, q, s.reporter, e)

		return
	}

	s.renderDecisionCard(w, q, d.Identifier)
}
