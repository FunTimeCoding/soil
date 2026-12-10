package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readTunnel(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustTunnelGroups(x) {
		console.Format("TunnelGroup: %s\n", g.Format(f))
	}

	for _, t := range n.MustTunnels(x) {
		console.Format("Tunnel: %s\n", t.Format(f))
	}
}
