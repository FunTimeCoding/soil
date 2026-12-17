package mock_client

import (
	"context"
	"time"
)

func (c *Client) IntegerExists(
	x context.Context,
	_ string,
	_ time.Time,
) (bool, error) {
	return false, c.Failure
}
