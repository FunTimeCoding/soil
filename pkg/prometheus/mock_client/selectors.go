package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"slices"
)

func (c *Client) Selectors(
	_ context.Context,
	query string,
) ([]*selector.Selector, error) {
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
