package cookie_server

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	result := &Server{t: t}
	result.server = httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				result.mutex.Lock()
				result.seen = append(
					result.seen,
					fmt.Sprintf(
						"%s cookie=[%s]",
						q.URL.Path,
						q.Header.Get("Cookie"),
					),
				)
				result.mutex.Unlock()

				if strings.HasPrefix(q.URL.Path, "/set") {
					w.Header().Add(
						"Set-Cookie",
						"plain=1; Path=/; Max-Age=86400",
					)
					w.Header().Add(
						"Set-Cookie",
						"hidden=2; Path=/; HttpOnly; Max-Age=86400",
					)
				}

				if strings.HasPrefix(q.URL.Path, "/deep/set") {
					w.Header().Add(
						"Set-Cookie",
						"deep=3; Path=/deep; Max-Age=86400",
					)
				}

				writer.Print(w, "%s", "<title>site</title>")
			},
		),
	)
	t.Cleanup(result.server.Close)

	return result
}
