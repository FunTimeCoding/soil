package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/proxmox"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesProxmox(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithSecure(),
		upstream_server.WithAnswer(`{"data":{}}`),
	)
	host, port := upstream_server.HostPort(t, s.URL)
	c := proxmox.New(
		host,
		proxmox.WithToken("alfa@pve!test", "secret"),
		proxmox.WithPort(port),
		proxmox.WithUntrusted(),
	)
	t.Cleanup(c.Close)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := c.NodeStatus(x, "alfa")
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
