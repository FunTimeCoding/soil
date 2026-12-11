package endpoint_server

import (
	"crypto/tls"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"net"
	"testing"
)

func New(
	t *testing.T,
	c tls.Certificate,
	upgrade string,
	refusal string,
) *Server {
	t.Helper()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	assert.FatalOnError(t, e)
	result := &Server{
		t:           t,
		listener:    l,
		certificate: c,
		upgrade:     upgrade,
		refusal:     refusal,
	}
	t.Cleanup(func() { errors.LogClose(l) })
	go result.accept()

	return result
}
