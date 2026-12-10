package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
)

func (c *Client) Platforms(context.Context) ([]*platform.Platform, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
