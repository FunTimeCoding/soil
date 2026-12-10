package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readRacks(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, t := range n.MustRackTypes(x) {
		console.Format("RackType: %s\n", t.Format(f))
	}

	for _, r := range n.MustRackRoles(x) {
		console.Format("RackRole: %s\n", r.Format(f))
	}

	for _, r := range n.MustRacks(x) {
		console.Format("Rack: %s\n", r.Format(f))
	}

	for _, p := range n.MustCables(x) {
		console.Format("Cable: %s\n", p.Format(f))
	}
}
