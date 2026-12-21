package silent_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"net"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, e)
	result := &Server{listener: l, Port: l.Addr().(*net.TCPAddr).Port}
	go result.hold()
	t.Cleanup(result.Close)

	return result
}
