package mattermost_client_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"net/http"
	"net/http/httptest"
	"testing"
)

func New(
	t *testing.T,
	configure func(*http.ServeMux),
	options ...mattermost.Option,
) *Tester {
	t.Helper()
	result := &Tester{t: t, ready: make(chan struct{}), options: options}
	m := http.NewServeMux()
	m.HandleFunc("/api/v4/websocket", result.holdSocket)
	configure(m)
	s := httptest.NewServer(m)
	t.Cleanup(s.Close)
	result.server = s

	return result
}
