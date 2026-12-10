package mock_client

import "context"

func (c *Client) NextIdentifier(context.Context) (int, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	result := c.nextIdentifier
	c.nextIdentifier++

	return result, nil
}
