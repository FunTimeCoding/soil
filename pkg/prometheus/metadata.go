package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Metadata(x context.Context, metric string) (map[string][]v1.Metadata, error) {
	return c.client.Metadata(x, metric, "")
}
