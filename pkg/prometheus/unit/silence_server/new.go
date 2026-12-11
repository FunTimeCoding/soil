package silence_server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	silences string,
) *Server {
	t.Helper()
	result := &Server{silences: silences}
	result.Server = httptest.NewServer(http.HandlerFunc(result.serve))
	t.Cleanup(result.Close)

	return result
}
