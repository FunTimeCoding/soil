package mock_client

import (
	"context"
	"time"
)

func (c *Client) AwaitJob(
	_ context.Context,
	_ string,
	_ string,
	_ time.Duration,
) error {
	return c.Failure
}
