package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Targets(x context.Context) (v1.TargetsResult, error) {
	return c.client.Targets(x)
}
