package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
)

func (c *Client) Prefixes(context.Context) ([]*prefix.Prefix, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
