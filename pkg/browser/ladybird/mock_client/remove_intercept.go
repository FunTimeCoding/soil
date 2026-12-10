package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) RemoveIntercept(
	_ context.Context,
	intercept string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, found := c.intercepts[intercept]; !found {
		return not_found.New("intercept", intercept)
	}

	delete(c.intercepts, intercept)

	return nil
}
