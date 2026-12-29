package netbox_tester

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/physical_address"
)

func PhysicalAddress() *physical_address.Address {
	v := netbox.NewMACAddressWithDefaults()
	v.SetId(2602)
	v.SetMacAddress(constant.FixturePhysicalAddress)
	v.SetDisplay(constant.FixturePhysicalAddress)

	return physical_address.New(v)
}
