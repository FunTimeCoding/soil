package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) RacksByName(
	_ context.Context,
	_ string,
) ([]*rack.Rack, error) {
	return nil, c.Failure
}
