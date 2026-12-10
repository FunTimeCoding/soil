package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readIPAM(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, t := range n.MustServiceTemplates(x) {
		console.Format("ServiceTemplate: %s\n", t.Format(f))
	}

	for _, s := range n.MustServices(x) {
		console.Format("Services: %s\n", s.Format(f))
	}

	if false {
		for _, g := range n.MustVirtualNetworkGroups(x) {
			console.Format("VirtualNetworkGroup: %s\n", g.Format(f))
		}
	}

	for _, e := range n.MustVirtualNetworks(x) {
		console.Format("VirtualNetwork: %s\n", e.Format(f))
	}

	for _, u := range n.MustSystemNumbers(x) {
		console.Format("SystemNumber: %s\n", u.Format(f))
	}
}
