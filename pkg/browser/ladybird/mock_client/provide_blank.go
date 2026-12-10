package mock_client

import "context"

func (c *Client) ProvideBlank(
	_ context.Context,
	identifier string,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.provided = append(c.provided, identifier)

	return nil
}
