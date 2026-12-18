package mock_client

import (
	"context"
	"time"
)

func (c *Client) LabelValues(
	_ context.Context,
	_ time.Time,
	_ time.Time,
	label string,
) ([]string, error) {
	c.Asked = append(c.Asked, label)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Names, nil
}
