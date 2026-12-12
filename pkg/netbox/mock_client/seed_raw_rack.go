package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) SeedRawRack(v *netbox.Rack) {
	v.SetId(c.nextIdentifier())
	c.racks = append(c.racks, rack.New(v))
}
