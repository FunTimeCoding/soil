package mock_client

import "github.com/prometheus/client_golang/api/prometheus/v1"

func (c *Client) SeedMetadata(
	metric string,
	m v1.Metadata,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.metadata[metric] = append(c.metadata[metric], m)
}
