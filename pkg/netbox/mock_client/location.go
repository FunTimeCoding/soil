package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/location"
)

func (c *Client) Location(
	_ context.Context,
	_ string,
) (*location.Location, error) {
	return nil, c.Failure
}
