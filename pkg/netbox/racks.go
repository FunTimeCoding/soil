package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Racks(x context.Context) ([]*rack.Rack, error) {
	if len(c.cache.Racks) != 0 {
		return c.cache.Racks, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Rack, bool, error) {
			result, _, f := c.client.DcimAPI.DcimRacksList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	c.cache.Racks = rack.NewSlice(rows)

	return c.cache.Racks, nil
}
