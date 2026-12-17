package ollama

import "context"

func (c *Client) Version(x context.Context) (string, error) {
	return c.client.Version(x)
}
