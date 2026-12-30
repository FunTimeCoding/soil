package mock_client

import "context"

func (c *Client) DefaultIssuer(
	_ context.Context,
	mount string,
) (string, error) {
	if c.Failure != nil {
		return "", c.Failure
	}

	return c.mounted(mount).Chosen, nil
}
