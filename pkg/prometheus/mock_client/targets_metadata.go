package mock_client

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"slices"
)

func (c *Client) TargetsMetadata(x context.Context) ([]v1.MetricMetadata, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.targetsMetadata), nil
}
