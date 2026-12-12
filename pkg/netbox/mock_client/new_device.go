package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
)

func newDevice(
	identifier int64,
	name string,
	tags []string,
	n *tenant.Tenant,
) *device.Device {
	v := netbox.NewDeviceWithDefaults()
	v.SetId(identifier)
	v.SetName(name)

	for _, t := range tags {
		v.Tags = append(v.Tags, *netbox.NewNestedTag(t, 0, t, t, ""))
	}

	if n != nil {
		v.SetTenant(
			*netbox.NewBriefTenant(n.Name, n.Identifier, n.Name, n.Name, ""),
		)
	}

	return device.New(v)
}
