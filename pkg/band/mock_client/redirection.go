package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Redirection(context.Context) (*response.Redirection, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.failure != nil {
		return nil, c.failure
	}

	result := response.NewRedirection()
	result.ListenerEnabled = c.listener

	return result, nil
}
