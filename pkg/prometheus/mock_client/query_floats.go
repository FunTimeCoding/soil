package mock_client

import (
	"context"
	"time"
)

func (c *Client) QueryFloats(
	x context.Context,
	_ string,
	_ time.Time,
) (map[string]float64, error) {
	return nil, c.Failure
}
