package web

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"net/http"
)

func (s *Server) dismiss(
	w http.ResponseWriter,
	q *http.Request,
) {
	d, okay := s.decisionIdentifier(q.Context(), w, q)

	if !okay {
		return
	}

	state := constant.State(q.FormValue(constant.StateParameter))

	switch state {
	case constant.StateDeclined, constant.StateIrrelevant,
		constant.StatePostponed:

		if e := s.decisions.Dismiss(q.Context(), d.Identifier, state); e != nil {
			s.view.Answer(w, q, s.reporter, e)

			return
		}
	default:
		s.view.Answer(
			w,
			q,
			s.reporter,
			validation.New("invalid state: %s", state),
		)

		return
	}

	s.renderDecisionCard(w, q, d.Identifier)
}
