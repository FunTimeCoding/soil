package mock_socket

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/mattermost/mattermost/server/public/model"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	result := &Server{t: t, connected: make(chan struct{})}
	m := http.NewServeMux()
	m.HandleFunc(join.Empty(model.APIURLSuffix, "/websocket"), result.serve)
	result.server = httptest.NewServer(m)
	t.Cleanup(result.Close)

	return result
}
