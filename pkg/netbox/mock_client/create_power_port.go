package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
)

func (c *Client) CreatePowerPort(
	_ context.Context,
	d *device.Device,
	name string,
) (*power_port.Port, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v := netbox.NewPowerPortWithDefaults()
	v.SetId(c.nextIdentifier())
	v.SetName(name)
	v.Device.SetName(d.Name)
	result := power_port.New(v)
	c.ports[d.Identifier] = append(c.ports[d.Identifier], result)
	c.record("CreatePowerPort", d.Name, name)

	return result, nil
}
