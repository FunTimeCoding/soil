package silent_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"net"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	l, e := net.Listen(systemConstant.Transmission, "127.0.0.1:0")
	assert.FatalOnError(t, e)
	t.Cleanup(func() { errors.LogClose(l) })

	return &Server{t: t, listener: l.(*net.TCPListener)}
}
