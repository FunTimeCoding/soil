package mock_client

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Targets(x context.Context) (v1.TargetsResult, error) {
	return v1.TargetsResult{}, c.Failure
}
