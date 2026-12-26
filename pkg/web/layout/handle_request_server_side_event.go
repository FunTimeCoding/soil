package layout

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func HandleRequestServerSideEvent(
	n face.EventNotifier,
	render func(
		http.ResponseWriter,
		http.Flusher,
		*http.Request,
		*stream_event.Event,
	),
) http.HandlerFunc {
	return HandleLimitedServerSideEvent(n, constant.PushTimeout, render)
}
