package mock_client

import (
	"context"
	"time"
)

func (c *Client) Labels(
	x context.Context,
	_ time.Time,
	_ time.Time,
) ([]string, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Names, nil
}
