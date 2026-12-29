package web

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/web/board_page"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/web/concern_page"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"net/http"
	"time"
)

func (s *Server) event() http.HandlerFunc {
	return layout.HandleServerSideEvent(
		s.notifier,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			_ *stream_event.Event,
		) {
			p := board_page.New(s.board, s.service.Values())

			for _, v := range s.board.Entries() {
				rows := p.Rows(v)

				if rows == nil {
					continue
				}

				layout.PushEvent(w, board_page.EventName(v.Label), rows)
			}

			layout.PushEvent(
				w,
				constant.ConcernEvent,
				concern_page.Board(s.overview.Board(), time.Now()),
			)
			f.Flush()
		},
	)
}
