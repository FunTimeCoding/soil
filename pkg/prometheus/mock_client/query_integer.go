package mock_client

import (
	"context"
	"time"
)

func (c *Client) QueryInteger(
	x context.Context,
	_ string,
	_ time.Time,
) (int, error) {
	return 0, c.Failure
}
