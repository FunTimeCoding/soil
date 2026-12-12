package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
)

func (c *Client) CreateCable(
	_ context.Context,
	a *network.Interface,
	b *network.Interface,
) (*cable.Cable, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.record("CreateCable", a.Name, b.Name)
	v := netbox.NewCableWithDefaults()
	v.SetId(c.nextIdentifier())

	return cable.New(v), nil
}
