package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func (c *Client) SeedRawDevice(v *netbox.Device) *device.Device {
	v.SetId(c.nextIdentifier())
	result := device.New(v)
	c.devices = append(c.devices, result)

	return result
}
