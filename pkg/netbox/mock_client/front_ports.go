package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/front_port"
)

func (c *Client) FrontPorts(context.Context) ([]*front_port.Port, error) {
	return nil, c.Failure
}
