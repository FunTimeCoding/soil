package page_server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	pages ...string,
) *Server {
	t.Helper()
	result := &Server{pages: pages}
	result.Server = httptest.NewServer(http.HandlerFunc(result.serve))
	t.Cleanup(result.Close)

	return result
}
