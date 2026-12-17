package mock_client

import (
	"context"
	"time"
)

func (c *Client) QueryIntegers(
	x context.Context,
	_ string,
	_ time.Time,
) (map[string]int, error) {
	return nil, c.Failure
}
