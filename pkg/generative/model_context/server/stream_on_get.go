package server

import (
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"net/http"
)

func streamOnGet(h http.Handler) http.Handler {
	c := stopping.Cancel(h)

	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			if q.Method == http.MethodGet {
				c.ServeHTTP(w, q)

				return
			}

			h.ServeHTTP(w, q)
		},
	)
}
