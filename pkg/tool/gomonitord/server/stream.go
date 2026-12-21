package server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/convert"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"net/http"
)

func (s *Server) stream() http.HandlerFunc {
	return layout.HandleServerSideEvent(
		s.service,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			_ *stream_event.Event,
		) {
			claims, e := s.service.Claims()

			if e != nil {
				s.reporter.CaptureException(e)

				return
			}

			if _, g := fmt.Fprintf(
				w,
				constant.EventFormat,
				notation.Marshal(convert.Claims(claims)),
			); g != nil {
				return
			}

			f.Flush()
		},
	)
}
