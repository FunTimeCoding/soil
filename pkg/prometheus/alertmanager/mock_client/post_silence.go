package mock_client

import (
	"context"
	"time"
)

func (c *Client) PostSilence(
	x context.Context,
	_ string,
	_ string,
	_ string,
	_ time.Time,
	_ time.Time,
) (string, error) {
	return "", c.failure
}
