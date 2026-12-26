package stream_tester

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"maragu.dev/gomponents"
	"net/http"
)

func pushText(
	w http.ResponseWriter,
	f http.Flusher,
	e *stream_event.Event,
) {
	if e != nil {
		layout.PushEvent(w, e.Name, gomponents.Text(e.Text))
	}

	f.Flush()
}
