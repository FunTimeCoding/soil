package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/module"
)

func (c *Client) MustModules(x context.Context) []*module.Module {
	result, e := c.Modules(x)
	errors.Panic(e)

	return result
}
