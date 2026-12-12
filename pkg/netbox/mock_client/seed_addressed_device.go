package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SeedAddressedDevice(
	name string,
	address string,
	tags ...string,
) *device.Device {
	v := newDevice(c.nextIdentifier(), name, tags, nil).Raw
	v.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			address,
			address,
			*netbox.NewBriefIPAddressFamilyWithDefaults(),
			0,
			nil,
			"",
		),
	)
	result := device.New(v)
	c.devices = append(c.devices, result)

	return result
}
