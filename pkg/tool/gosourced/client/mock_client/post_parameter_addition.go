package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
)

func (c *Client) PostParameterAddition(
	_ context.Context,
	b client.AdditionRequest,
) (client.AdditionResponse, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Added = append(c.Added, b)

	if c.Failure != nil {
		return client.AdditionResponse{}, c.Failure
	}

	return c.Addition, nil
}
