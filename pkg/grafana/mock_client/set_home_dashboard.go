package mock_client

import "context"

func (c *Client) SetHomeDashboard(
	_ context.Context,
	identifier string,
) error {
	if e := c.failures.Caller(); e != nil {
		return e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.home = identifier

	return nil
}
