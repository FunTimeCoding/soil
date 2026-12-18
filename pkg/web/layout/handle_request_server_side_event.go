package layout

import (
	"github.com/funtimecoding/soil/pkg/event/stream_event"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"net/http"
	"time"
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
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		flusher, okay := w.(http.Flusher)

		if !okay {
			http.Error(
				w,
				"streaming not supported",
				http.StatusInternalServerError,
			)

			return
		}

		w.Header().Set(constant.ContentTypeHeader, constant.EventStream)
		w.Header().Set(constant.CacheControlHeader, constant.RevalidateCache)
		w.Header().Set("Connection", "keep-alive")
		flusher.Flush()
		subscription := n.Subscribe()
		defer n.Unsubscribe(subscription)
		render(w, flusher, r, nil)

		for {
			select {
			case <-r.Context().Done():
				return
			case <-stopping.Done(r.Context()):
				return
			case e := <-subscription:
				if e != nil {
					render(w, flusher, r, e)

					continue
				}

				time.Sleep(1 * time.Second)
				held := drain(subscription)
				render(w, flusher, r, nil)

				for _, h := range held {
					render(w, flusher, r, h)
				}
			}
		}
	}
}
