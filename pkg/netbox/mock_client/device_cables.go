package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
)

func (c *Client) DeviceCables(
	_ context.Context,
	_ string,
) ([]*cable.Cable, error) {
	return nil, c.Failure
}
