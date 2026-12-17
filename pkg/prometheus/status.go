package prometheus

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Status(x context.Context) (v1.RuntimeinfoResult, error) {
	return c.client.Runtimeinfo(x)
}
