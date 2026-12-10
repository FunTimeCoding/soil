package mock_client

import (
	"context"
	"fmt"
)

func (c *Client) AddIntercept(
	_ context.Context,
	context string,
) (string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, e := c.find(context); e != nil {
		return "", e
	}

	result := fmt.Sprintf("intercept-%d", len(c.intercepts)+1)
	c.intercepts[result] = context

	return result, nil
}
