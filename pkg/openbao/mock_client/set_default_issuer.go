package mock_client

import "context"

func (c *Client) SetDefaultIssuer(
	_ context.Context,
	mount string,
	identifier string,
) error {
	if e := c.refused(); e != nil {
		return e
	}

	n := c.mounted(mount)
	n.Chosen = identifier
	n.Choices++

	return nil
}
