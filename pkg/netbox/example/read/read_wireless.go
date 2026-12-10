package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readWireless(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustWirelessNetworkGroups(x) {
		console.Format("WirelessNetworkGroup: %s\n", g.Format(f))
	}

	for _, e := range n.MustWirelessNetworks(x) {
		console.Format("WirelessNetwork: %s\n", e.Format(f))
	}

	if false {
		for _, l := range n.MustWirelessLinks(x) {
			console.Format("WirelessLink: %s\n", l.Format(f))
		}
	}
}
