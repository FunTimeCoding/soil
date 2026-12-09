package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"slices"
)

func (c *Client) DeleteIssue(
	_ context.Context,
	key string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return e
	}

	for k, i := range c.Issues {
		if i.Key == key {
			c.Issues = slices.Delete(c.Issues, k, k+1)

			return nil
		}
	}

	return not_found.New("issue", key)
}
