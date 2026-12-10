package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/module_type"
)

func (c *Client) MustModuleTypes(x context.Context) []*module_type.Type {
	result, e := c.ModuleTypes(x)
	errors.PanicOnError(e)

	return result
}
