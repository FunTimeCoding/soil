package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/netbox-community/go-netbox/v4"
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

	q := netbox.NewWritableLocationRequest(
		name,
		slug(name),
		netbox.DeviceWithConfigContextRequestSite{Int32: &s.Identifier},
	)
	result, _, f := c.client.DcimAPI.DcimLocationsCreate(x).WritableLocationRequest(
		*q,
	).Execute()

	if f != nil {
		return nil, refusal.Classify(f)
	}

	return location.New(result), nil
}
