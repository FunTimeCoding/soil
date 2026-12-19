package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
)

func (c *Client) DeviceInterfaces(
	_ context.Context,
	device int64,
) (interface_list.List, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.interfaces[device], nil
}
