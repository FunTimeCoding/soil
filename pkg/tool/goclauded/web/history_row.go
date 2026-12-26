package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/timeline_entry"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/history_page"
	"net/http"
)

func (s *Server) historyRow(
	w http.ResponseWriter,
	q *http.Request,
) {
	e, okay := s.historyEvent(w, q)

	if !okay {
		return
	}

	entry := timeline_entry.New(e)
	entry.Full = true
	s.view.RenderFragment(w, history_page.Row(entry, true))
}
