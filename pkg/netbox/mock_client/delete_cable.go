package mock_client

import (
	"context"
	"strconv"
)

func (c *Client) DeleteCable(
	_ context.Context,
	identifier int64,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	c.record("DeleteCable", strconv.Itoa(int(identifier)))

	return nil
}
