package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rear_port"
)

func (c *Client) RearPorts(context.Context) ([]*rear_port.Port, error) {
	return nil, c.Failure
}
