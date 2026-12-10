package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readVirtual(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, g := range n.MustClusterGroups(x) {
		console.Format("ClusterGroup: %s\n", g.Format(f))
	}

	for _, t := range n.MustClusterTypes(x) {
		console.Format("ClusterType: %s\n", t.Format(f))
	}

	for _, c := range n.MustClusters(x) {
		console.Format("Cluster: %s\n", c.Format(f))
	}

	for _, m := range n.MustVirtualMachines(x) {
		console.Format("VirtualMachine: %s\n", m.Format(f))
	}
}
