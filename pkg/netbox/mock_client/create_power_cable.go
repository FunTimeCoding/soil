package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
)

func (c *Client) CreatePowerCable(
	_ context.Context,
	o *power_outlet.Outlet,
	p *power_port.Port,
) (*cable.Cable, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	o.ConnectedDevice = p.Device
	o.ConnectedPort = p.Name
	c.record("CreatePowerCable", o.Name, p.Name)
	v := netbox.NewCableWithDefaults()
	v.SetId(c.nextIdentifier())

	return cable.New(v), nil
}
