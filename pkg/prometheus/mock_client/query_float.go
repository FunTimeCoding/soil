package mock_client

import (
	"context"
	"time"
)

func (c *Client) QueryFloat(
	x context.Context,
	q string,
	_ time.Time,
) (float64, error) {
	if c.Failure != nil {
		return 0, c.Failure
	}

	return c.floats[q], nil
}
