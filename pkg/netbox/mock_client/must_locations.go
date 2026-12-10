package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/location"
)

func (c *Client) MustLocations(x context.Context) []*location.Location {
	result, e := c.Locations(x)
	errors.PanicOnError(e)

	return result
}
