package assistant

import "time"

func (c *Client) WithBackoff(
	minimum time.Duration,
	maximum time.Duration,
) *Client {
	c.supervisor.WithBackoff(minimum, maximum)

	return c
}
