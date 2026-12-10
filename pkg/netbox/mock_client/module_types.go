package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/module_type"
)

func (c *Client) ModuleTypes(context.Context) ([]*module_type.Type, error) {
	return nil, c.Failure
}
