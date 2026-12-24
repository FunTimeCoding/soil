package web

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"net/http"
	"strconv"
)

func (s *Server) eventStream() http.HandlerFunc {
	return layout.HandleRequestServerSideEvent(
		s.notifier,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			r *http.Request,
			_ *stream_event.Event,
		) {
			name := r.URL.Query().Get(constant.Subscriber)

			if name == "" {
				return
			}

			events, e := s.event.NextEvents(
				r.Context(),
				name,
				kindList(r),
				streamOverride(r),
				constant.StreamBatch,
			)

			if e != nil {
				return
			}

			for _, v := range events {
				layout.PushPayload(
					w,
					constant.EventStreamName,
					strconv.FormatUint(uint64(v.Identifier), 10),
					string(notation.Marshal(newStreamEvent(v))),
				)
			}

			f.Flush()
		},
	)
}
