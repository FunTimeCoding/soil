package mock_client

import "context"

func (c *Client) DeleteCookies(
	_ context.Context,
	context string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	v, e := c.find(context)

	if e != nil {
		return e
	}

	c.cleared = append(c.cleared, v.Locator)

	return nil
}
