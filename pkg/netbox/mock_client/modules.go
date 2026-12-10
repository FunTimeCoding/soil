package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/module"
)

func (c *Client) Modules(context.Context) ([]*module.Module, error) {
	return nil, c.Failure
}
