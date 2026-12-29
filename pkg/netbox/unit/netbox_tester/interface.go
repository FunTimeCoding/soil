package netbox_tester

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func Interface(identifier int64) *network.Interface {
	v := netbox.NewInterfaceWithDefaults()
	v.SetId(identifier)

	return network.New(v)
}
