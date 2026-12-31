package mock_client

import (
	"context"
	"slices"
	"time"
)

func (c *Client) References(context.Context) ([]time.Time, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return slices.Clone(c.references), nil
}
