package mock_client

import "github.com/prometheus/client_golang/api/prometheus/v1"

func (c *Client) SeedTargetsMetadata(m ...v1.MetricMetadata) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.targetsMetadata = append(c.targetsMetadata, m...)
}
