package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/console_server_port"
)

func (c *Client) ConsoleServerPorts(context.Context) ([]*console_server_port.Port, error) {
	return nil, c.Failure
}
