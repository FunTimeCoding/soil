package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateLocation(
	x context.Context,
	name string,
	siteName string,
) (*location.Location, error) {
	s, e := c.Site(x, siteName)

	if e != nil {
		return nil, e
	}

	q := netbox.NewWritableLocationRequest(name, s.Identifier, slug(name))
	result, _, f := c.client.DcimAPI.DcimLocationsCreate(x).WritableLocationRequest(
		*q,
	).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return location.New(result), nil
}
