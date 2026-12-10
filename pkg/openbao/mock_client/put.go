package mock_client

import (
	"context"
	"maps"
)

func (c *Client) Put(
	_ context.Context,
	path string,
	values map[string]string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if c.failWrite != nil {
		return c.failWrite
	}

	c.secrets[path] = maps.Clone(values)

	return nil
}
