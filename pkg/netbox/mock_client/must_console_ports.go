package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/console_port"
)

func (c *Client) MustConsolePorts(x context.Context) []*console_port.Port {
	result, e := c.ConsolePorts(x)
	errors.PanicOnError(e)

	return result
}
