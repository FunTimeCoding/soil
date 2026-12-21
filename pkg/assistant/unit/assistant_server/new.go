package assistant_server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	result := &Server{
		t:          t,
		dialed:     make(chan struct{}, 64),
		subscribed: make(chan struct{}, 64),
	}
	result.server = httptest.NewServer(http.HandlerFunc(result.accept))
	t.Cleanup(result.server.Close)

	return result
}
