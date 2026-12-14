package secure_server

import (
	"github.com/funtimecoding/soil/pkg/web/certificate_tester"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	c *certificate_tester.Certificate,
) *httptest.Server {
	t.Helper()
	result := httptest.NewUnstartedServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			},
		),
	)
	result.TLS = c.Configuration()
	result.StartTLS()
	t.Cleanup(result.Close)

	return result
}
