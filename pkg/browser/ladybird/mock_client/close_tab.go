package mock_client

import "context"

func (c *Client) CloseTab(
	_ context.Context,
	context string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	for i, v := range c.contexts {
		if v.Identifier == context {
			c.contexts = append(c.contexts[:i], c.contexts[i+1:]...)

			return nil
		}
	}

	_, e := c.find(context)

	return e
}
