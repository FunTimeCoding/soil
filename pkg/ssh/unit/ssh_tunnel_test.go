package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/ssh/unit/tunnel_tester"
	"io"
	"testing"
	"time"
)

func TestTunnelReachesTargetBehindServer(t *testing.T) {
	o := tunnel_tester.New(t)
	n := o.Tunnel()
	t.Cleanup(n.Close)
	port, e := n.Start(t.Context())
	assert.NoError(t, e)
	o.Live(port)
}

func TestTunnelCloseEndsLiveConnectionAndIsSafeTwice(t *testing.T) {
	o := tunnel_tester.New(t)
	n := o.Tunnel()
	port, e := n.Start(t.Context())
	assert.NoError(t, e)
	c := o.Live(port)
	closed := make(chan struct{})
	go func() {
		n.Close()
		n.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("Close waited on the live connection")
	}

	assert.ErrorIs(t, o.Ended(c), io.EOF)
}

func TestCancelledStartEndsTunnel(t *testing.T) {
	o := tunnel_tester.New(t)
	n := o.Tunnel()
	t.Cleanup(n.Close)
	x, cancel := context.WithCancel(t.Context())
	port, e := n.Start(x)
	assert.NoError(t, e)
	c := o.Live(port)
	cancel()
	assert.ErrorIs(t, o.Ended(c), io.EOF)
}

func TestNeverStartedTunnelCloses(t *testing.T) {
	n := tunnel_tester.New(t).Tunnel()
	n.Close()
	n.Close()
}
