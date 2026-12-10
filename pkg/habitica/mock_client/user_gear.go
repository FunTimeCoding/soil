package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/gear"
)

func (c *Client) UserGear(context.Context) (*gear.Gear, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.gear, nil
}
