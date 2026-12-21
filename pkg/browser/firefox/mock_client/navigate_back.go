package mock_client

import "context"

func (c *Client) NavigateBack(x context.Context, identifier int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return e
	}

	_, _, f := c.findTab(identifier)

	return f
}
