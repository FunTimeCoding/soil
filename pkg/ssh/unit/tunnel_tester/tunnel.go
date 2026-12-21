package tunnel_tester

import (
	"github.com/funtimecoding/soil/pkg/ssh/ssh_server"
	"github.com/funtimecoding/soil/pkg/ssh/tunnel"
)

func (o *Tester) Tunnel() *tunnel.Tunnel {
	o.t.Helper()

	return tunnel.New(
		ssh_server.New(o.t).Dial(),
		o.target.Listener.Addr().String(),
	)
}
