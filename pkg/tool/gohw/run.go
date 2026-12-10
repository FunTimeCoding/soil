package gohw

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/netbox/face"
	"log"
)

func Run(
	x context.Context,
	n face.NetBoxClient,
	hostname string,
) {
	if n.MustDevice(x, hostname) != nil {
		return
	}

	f := consoleConstant.ExtendedColorFormat.Copy().Tag(
		consoleConstant.TagIdentifier,
	)
	console.Format("Hostname: %s\n", hostname)
	console.Format("Role: %s\n", n.MustDeviceRole(x, "default").Format(f))
	console.Format("Type: %s\n", n.MustDeviceType(x, "default").Format(f))
	console.Format("Site: %s\n", n.MustSite(x, "default").Format(f))
	console.Format("Tenant: %s\n", n.MustTenant(x, "default").Format(f))
	ip, mask, e := primaryInterface()

	if e != nil {
		log.Panicf("interface fail: %v", e)
	}

	ones, _ := mask.Size()
	console.Format("Primary IP: %s/%d\n", ip.String(), ones)
}
