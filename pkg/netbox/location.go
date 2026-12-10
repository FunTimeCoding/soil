package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/location"
)

func (c *Client) Location(
	x context.Context,
	n string,
) (*location.Location, error) {
	result, e := c.Locations(x)

	if e != nil {
		return nil, e
	}

	for _, l := range result {
		if l.Name == n {
			return l, nil
		}
	}

	return nil, not_found.New(constant.LocationKind, n)
}
