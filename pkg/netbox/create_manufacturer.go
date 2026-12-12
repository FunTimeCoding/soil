package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateManufacturer(
	x context.Context,
	name string,
) (*manufacturer.Manufacturer, error) {
	q := netbox.NewManufacturerRequest(name, slug(name))
	result, _, e := c.client.DcimAPI.DcimManufacturersCreate(x).ManufacturerRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Manufacturers = nil

	return manufacturer.New(result), nil
}
