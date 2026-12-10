package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/console_port"
)

func (c *Client) ConsolePorts(context.Context) ([]*console_port.Port, error) {
	return nil, c.Failure
}
