package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Racks(x context.Context) ([]*rack.Rack, error) {
	if len(c.cache.Racks) != 0 {
		return c.cache.Racks, nil
	}

	result, _, e := c.client.DcimAPI.DcimRacksList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Racks = rack.NewSlice(result.Results)

	return c.cache.Racks, nil
}
