package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/web/decision_page"
	"net/http"
)

func (s *Server) decide(
	w http.ResponseWriter,
	q *http.Request,
) {
	d, okay := s.decisionIdentifier(w, q)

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

	s.service.Decide(
		d.Identifier,
		constant.InputKind(q.FormValue(constant.KindParameter)),
		value,
	)
	s.renderCard(w, q, d.Identifier)
}
