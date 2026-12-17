package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	"github.com/funtimecoding/soil/pkg/netbox"
)

func readDCIM(
	x context.Context,
	n *netbox.Client,
	f *option.Format,
) {
	readDevices(x, n, f)
	readRacks(x, n, f)
	readModules(x, n, f)
	readPorts(x, n, f)
}
