package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Locations(x context.Context) ([]*location.Location, error) {
	result, _, e := c.client.DcimAPI.DcimLocationsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return location.NewSlice(result.Results), nil
}
