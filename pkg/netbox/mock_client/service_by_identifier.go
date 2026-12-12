package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) ServiceByIdentifier(
	_ context.Context,
	identifier int64,
) (*service.Service, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	i, e := c.heldService(identifier)

	if e != nil {
		return nil, e
	}

	return c.services[i], nil
}
