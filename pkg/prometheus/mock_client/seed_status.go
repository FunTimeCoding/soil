package mock_client

import "github.com/prometheus/client_golang/api/prometheus/v1"

func (c *Client) SeedStatus(v v1.RuntimeinfoResult) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.status = v
}
