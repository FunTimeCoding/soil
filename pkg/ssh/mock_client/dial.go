package mock_client

import "context"

func (c *Client) Dial(x context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Dialed++

	return x.Err()
}
