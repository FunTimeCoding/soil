package mock_client

import (
	"context"
	"slices"
)

func (c *Client) DeleteService(
	_ context.Context,
	identifier int64,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	i, e := c.heldService(identifier)

	if e != nil {
		return e
	}

	c.services = slices.Delete(c.services, i, i+1)
	c.record("DeleteService")

	return nil
}
