package fritz_server

import (
	"github.com/funtimecoding/soil/pkg/fritz/constant"
	"github.com/funtimecoding/soil/pkg/system/writer"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	status int,
	body string,
) string {
	t.Helper()
	s := httptest.NewServer(
		http.HandlerFunc(
			func(
				w http.ResponseWriter,
				q *http.Request,
			) {
				if q.Header.Get(webConstant.Authorization) == "" {
					w.Header().Set(
						webConstant.Authenticate,
						constant.FixtureChallenge,
					)
					w.WriteHeader(http.StatusUnauthorized)

					return
				}

				w.Header().Set(webConstant.ContentType, constant.ContentType)
				w.WriteHeader(status)
				writer.Print(w, "%s", body)
			},
		),
	)
	t.Cleanup(s.Close)

	return s.URL
}
