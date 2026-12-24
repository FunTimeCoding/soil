package web

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"net/http"
)

func (s *Server) event() http.HandlerFunc {
	return layout.HandleRequestServerSideEvent(
		s.notifier,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			r *http.Request,
			_ *stream_event.Event,
		) {
			layout.PushEvent(
				w,
				constant.WhitelistEvent,
				s.whitelistTable(r.Context()),
			)
			layout.PushEvent(
				w,
				constant.CookiesEvent,
				s.cookieTable(r.Context()),
			)
			f.Flush()
		},
	)
}
