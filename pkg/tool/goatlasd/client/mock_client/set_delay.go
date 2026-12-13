package mock_client

import "time"

func (c *Client) SetDelay(d time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.delay = d
}
