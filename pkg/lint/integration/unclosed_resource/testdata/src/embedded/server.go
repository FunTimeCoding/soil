package example

import (
	"net/http"
	"testing"
)

type Server struct {
	response *http.Response
}

func (s *Server) Close() {
	_ = s.response.Body.Close()
}

func openServer() *Server {
	r, _ := http.Get("http://example.com")

	return &Server{response: r}
}

func newServer(t *testing.T) *Server {
	result := openServer()
	t.Cleanup(result.Close)

	return result
}
