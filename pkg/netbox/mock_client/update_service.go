package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_change"
)

func (c *Client) UpdateService(
	_ context.Context,
	identifier int64,
	d *service_change.Change,
) (*service.Service, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	i, e := c.heldService(identifier)

	if e != nil {
		return nil, e
	}

	v := c.services[i].Raw

	if d.Name != nil {
		v.Name = *d.Name
	}

	if d.Protocol != nil {
		setProtocol(v, *d.Protocol)
	}

	if d.Ports != nil {
		v.Ports = *d.Ports
	}

	if d.Addresses != nil {
		c.assignAddresses(v, *d.Addresses)
	}

	if d.Description != nil {
		v.SetDescription(*d.Description)
	}

	if d.DomainNameOverride != nil {
		setOverride(v, *d.DomainNameOverride)
	}

	c.services[i] = c.buildService(v)
	c.record("UpdateService", v.Name)

	return c.services[i], nil
}
