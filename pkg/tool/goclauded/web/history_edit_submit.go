package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"net/http"
)

func (s *Server) historyEditSubmit(
	w http.ResponseWriter,
	q *http.Request,
) {
	e, okay := s.historyEvent(w, q)

	if !okay {
		return
	}

	if _, f := s.event.EditEvent(
		q.Context(),
		e.Identifier,
		q.FormValue(constant.Body),
	); f != nil {
		s.view.Answer(w, q, s.reporter, f)

		return
	}

	s.historyRow(w, q)
}
