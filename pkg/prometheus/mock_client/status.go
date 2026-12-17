package mock_client

import (
	"context"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) Status(x context.Context) (v1.RuntimeinfoResult, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.status, c.Failure
}
