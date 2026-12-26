package stream_tester

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"net/http"
)

func WithRender(
	render func(http.ResponseWriter, http.Flusher, *stream_event.Event),
) Option {
	return func(o *Tester) {
		o.render = render
	}
}
