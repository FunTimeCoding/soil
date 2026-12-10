package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
)

func (c *Client) PrefixByDescription(
	_ context.Context,
	_ string,
) (*prefix.Prefix, error) {
	return nil, c.Failure
}
