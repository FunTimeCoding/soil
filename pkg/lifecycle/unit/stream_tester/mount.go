package stream_tester

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/lifecycle/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/route"
	"net/http"
)

func (o *Tester) mount(g *guard.Mux) {
	stream := layout.HandleLimitedServerSideEvent(
		o.Notifier,
		constant.FixtureStreamLimit,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			_ *http.Request,
			e *stream_event.Event,
		) {
			o.render(w, f, e)
		},
	)
	g.Open(
		route.Get("/stream"),
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			defer func() { o.Ended <- struct{}{} }()
			stream(w, r)
		},
	)
}
