package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) UpdateService(
	_ context.Context,
	identifier int64,
	body client.UpdateServiceRequest,
) (client.Service, error) {
	if c.Failure != nil {
		return client.Service{}, c.Failure
	}

	if c.UpdatedServices == nil {
		c.UpdatedServices = map[int64]client.UpdateServiceRequest{}
	}

	c.UpdatedServices[identifier] = body

	return client.Service{Identifier: identifier}, nil
}
