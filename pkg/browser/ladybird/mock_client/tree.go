package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
)

func (c *Client) Tree(context.Context) ([]*response.Context, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return append([]*response.Context{}, c.contexts...), nil
}
