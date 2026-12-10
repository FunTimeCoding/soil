package mock_client

import "context"

func (c *Client) HomeDashboard(context.Context) (string, error) {
	if e := c.failures.Caller(); e != nil {
		return "", e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return c.home, nil
}
