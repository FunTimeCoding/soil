package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/platform"
)

func (c *Client) Platform(
	_ context.Context,
	_ string,
) (*platform.Platform, error) {
	return nil, c.Failure
}
