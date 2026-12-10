package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
)

func (c *Client) Cables(context.Context) ([]*cable.Cable, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
