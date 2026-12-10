package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readDevices(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, l := range n.MustLocations(x) {
		console.Format("Location: %s\n", l.Format(f))
	}

	for _, s := range n.MustSites(x) {
		console.Format("Site: %s\n", s.Format(f))
	}

	for _, r := range n.MustDeviceRoles(x) {
		console.Format("DeviceRole: %s\n", r.Format(f))
	}

	for _, p := range n.MustPlatforms(x) {
		console.Format("Platform: %s\n", p.Format(f))
	}

	for _, m := range n.MustManufacturers(x) {
		console.Format("Manufacturer: %s\n", m.Format(f))
	}

	for _, t := range n.MustDeviceTypes(x) {
		console.Format("DeviceType: %s\n", t.Format(f))
	}

	for _, d := range n.MustDevices(x) {
		console.Format("Device: %s\n", d.Format(f))

		for _, i := range n.MustDeviceInterfaces(x, d.Identifier) {
			console.Format("  Interface: %s\n", i.Format(f))
		}

		if false {
			for _, i := range n.MustDeviceModuleBays(x, d.Name) {
				console.Format("  ModuleBay: %s\n", i.Format(f))
			}
		}
	}
}
