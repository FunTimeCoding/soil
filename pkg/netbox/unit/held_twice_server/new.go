package held_twice_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"net/http"
	"net/http/httptest"
)

func New(
	path string,
	one string,
) *httptest.Server {
	return httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, q *http.Request) {
				if q.URL.Path != path {
					http.NotFound(w, q)

					return
				}

				w.Header().Set("Content-Type", "application/json")
				_, e := fmt.Fprintf(
					w,
					`{"count":2,"next":null,"previous":null,"results":[%s,%s]}`,
					one,
					one,
				)
				errors.PanicOnError(e)
			},
		),
	)
}
