package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readModules(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, c := range n.MustVirtualChassis(x) {
		console.Format("VirtualChassis: %s\n", c.Format(f))
	}

	for _, t := range n.MustModuleTypes(x) {
		console.Format("ModuleType: %s\n", t.Format(f))
	}

	for _, m := range n.MustModules(x) {
		console.Format("Module: %s\n", m.Format(f))
	}

	for _, r := range n.MustInventoryItemRoles(x) {
		console.Format("InventoryItemRole: %s\n", r.Format(f))
	}

	for _, i := range n.MustInventoryItems(x) {
		console.Format("InventoryItem: %s\n", i.Format(f))
	}

	if false {
		for _, i := range n.MustModuleBays(x) {
			console.Format("ModuleBay: %s\n", i.Format(f))
		}
	}
}
