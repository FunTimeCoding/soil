package prometheus

import (
	"context"
	"time"
)

func (c *Client) QueryVector(x context.Context, q string) (float64, error) {
	return c.QueryFloat(x, q, time.Now().Add(-time.Hour))
}
