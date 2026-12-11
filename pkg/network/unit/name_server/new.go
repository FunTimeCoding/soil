package name_server

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"net"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	c, e := net.ListenPacket(
		constant.DatagramNetwork,
		net.JoinHostPort(constant.LocalhostAddressString, "0"),
	)
	assert.FatalOnError(t, e)
	result := &Server{t: t, connection: c}
	t.Cleanup(func() { errors.LogClose(c) })
	go result.serve()

	return result
}
