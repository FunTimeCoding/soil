package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) TargetsMetadata(
	x context.Context,
) ([]v1.MetricMetadata, error) {
	return c.client.TargetsMetadata(x, "", "", "")
}
