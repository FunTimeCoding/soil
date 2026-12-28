package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"net"
	"testing"
)

func TestRealRefusedDialIsUnreachable(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, e)
	address := l.Addr().String()
	assert.NoError(t, l.Close())
	_, e = net.Dial("tcp", address)
	assert.Error(t, e)
	f := connection.Classify(e)
	assert.True(t, unreachable.Is(f))
	assert.True(t, f.Refused())
}

func TestRealResetConnectionIsDropped(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	assert.NoError(t, e)
	defer errors.PanicClose(l)
	c, e := net.Dial("tcp", l.Addr().String())
	assert.NoError(t, e)
	defer errors.PanicClose(c)
	s, e := l.Accept()
	assert.NoError(t, e)
	assert.NoError(t, s.(*net.TCPConn).SetLinger(0))
	assert.NoError(t, s.Close())
	_, e = c.Read(make([]byte, 1))
	assert.Error(t, e)
	assert.True(t, dropped.Is(connection.Classify(e)))
}
