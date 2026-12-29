package mock_client

import "github.com/funtimecoding/soil/pkg/service_concern/concern_report"

func (c *Client) Seed(
	address string,
	r *concern_report.Report,
) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.reports[address] = r
}
