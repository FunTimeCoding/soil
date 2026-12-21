package mock_client

import "context"

func (c *Client) UngroupTab(x context.Context, identifier int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if e := c.failures.Caller(); e != nil {
		return e
	}

	_, t, f := c.findTab(identifier)

	if f != nil {
		return f
	}

	t.GroupIdentifier = 0

	return nil
}
