package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
)

func (c *Client) ConfigurationContexts(context.Context) ([]*configuration_context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.contexts, nil
}
