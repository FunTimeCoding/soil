package mock_client

import "context"

func (c *Client) Screenshot(
	_ context.Context,
	context string,
) ([]byte, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, e := c.find(context); e != nil {
		return nil, e
	}

	return c.image, nil
}
