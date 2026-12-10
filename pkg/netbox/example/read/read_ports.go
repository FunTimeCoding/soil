package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readPorts(
	n *netbox.Client,
	f *option.Format,
) {
	x := context.Background()

	for _, e := range n.MustPowerFeeds(x) {
		console.Format("PowerFeed: %s\n", e.Format(f))
	}

	for _, p := range n.MustPowerPanels(x) {
		console.Format("PowerPanel: %s\n", p.Format(f))
	}

	for _, p := range n.MustConsoleServerPorts(x) {
		console.Format("ConsoleServerPort: %s\n", p.Format(f))
	}

	for _, p := range n.MustConsolePorts(x) {
		console.Format("ConsolePort: %s\n", p.Format(f))
	}

	for _, o := range n.MustPowerOutlets(x) {
		console.Format("PowerOutlet: %s\n", o.Format(f))
	}

	for _, p := range n.MustPowerPorts(x) {
		console.Format("PowerPort: %s\n", p.Format(f))
	}

	if false {
		for _, p := range n.MustFrontPorts(x) {
			console.Format("FrontPort: %s\n", p.Format(f))
		}
	}

	for _, p := range n.MustRearPorts(x) {
		console.Format("RearPort: %s\n", p.Format(f))
	}

	for _, c := range n.MustVirtualDeviceContexts(x) {
		console.Format("VirtualDeviceContext: %s\n", c.Format(f))
	}

	for _, t := range n.MustDeviceBayTemplates(x) {
		console.Format("DeviceBayTemplate: %s\n", t.Format(f))
	}

	for _, p := range n.MustModuleTypeProfiles(x) {
		console.Format("ModuleTypeProfile: %s\n", p.Format(f))
	}
}
