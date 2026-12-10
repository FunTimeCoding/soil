package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
)

func (c *Client) MustModuleBays(x context.Context) []*module_bay.Bay {
	result, e := c.ModuleBays(x)
	errors.PanicOnError(e)

	return result
}
