package server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/limited_writer"
	"net/http"
)

func limitWrites(h http.Handler) http.Handler {
	return http.HandlerFunc(
		func(
			w http.ResponseWriter,
			q *http.Request,
		) {
			f, okay := w.(http.Flusher)

			if !okay {
				h.ServeHTTP(w, q)

				return
			}

			h.ServeHTTP(limited_writer.New(w, f, webConstant.PushTimeout), q)
		},
	)
}
