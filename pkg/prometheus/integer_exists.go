package prometheus

import (
	"context"
	"time"
)

func (c *Client) IntegerExists(
	x context.Context,
	q string,
	t time.Time,
) (bool, error) {
	result, e := c.QueryIntegers(x, q, t)

	if e != nil {
		return false, e
	}

	return len(result) > 0, nil
}
