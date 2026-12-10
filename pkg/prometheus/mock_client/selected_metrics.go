package mock_client

import (
	"context"
	"slices"
)

func (c *Client) SelectedMetrics(
	_ context.Context,
	query string,
) ([]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e, okay := c.failures[query]; okay {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.selected[query]), nil
}
