package traffic_observer

import (
	"github.com/funtimecoding/soil/pkg/metric/traffic_writer"
	"net/http"
	"strconv"
	"time"
)

func (o *Observer) Middleware(h http.Handler) http.Handler {
	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			started := time.Now()
			t := traffic_writer.New(
				w,
				q,
				func() {
					o.opened.WithLabelValues(route(q)).Inc()
					o.open.WithLabelValues(route(q)).Inc()
				},
			)
			defer func() {
				if t.Stream() {
					o.open.WithLabelValues(route(q)).Dec()

					return
				}

				o.request.WithLabelValues(
					route(q),
					strconv.Itoa(t.Status()),
				).Observe(time.Since(started).Seconds())
			}()
			h.ServeHTTP(t, q)
		},
	)
}
