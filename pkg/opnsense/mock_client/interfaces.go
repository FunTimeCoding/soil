package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/network_interface"
)

func (c *Client) Interfaces(context.Context) ([]*network_interface.Interface, error) {
	return nil, c.Failure
}
