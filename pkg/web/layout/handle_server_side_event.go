package layout

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/face"
	"net/http"
)

func HandleServerSideEvent(
	n face.EventNotifier,
	render func(
		http.ResponseWriter,
		http.Flusher,
		*stream_event.Event,
	),
) http.HandlerFunc {
	return HandleRequestServerSideEvent(
		n,
		func(
			w http.ResponseWriter,
			f http.Flusher,
			_ *http.Request,
			e *stream_event.Event,
		) {
			render(w, f, e)
		},
	)
}
