package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/console_server_port"
)

func (c *Client) MustConsoleServerPorts(x context.Context) []*console_server_port.Port {
	result, e := c.ConsoleServerPorts(x)
	errors.PanicOnError(e)

	return result
}
