package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Manufacturers(x context.Context) ([]*manufacturer.Manufacturer, error) {
	if len(c.cache.Manufacturers) != 0 {
		return c.cache.Manufacturers, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Manufacturer, bool, error) {
			result, _, f := c.client.DcimAPI.DcimManufacturersList(x).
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

	c.cache.Manufacturers = manufacturer.NewSlice(rows)

	return c.cache.Manufacturers, nil
}
