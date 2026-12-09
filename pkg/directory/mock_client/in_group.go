package mock_client

import "context"

func (c *Client) InGroup(
	_ context.Context,
	account string,
) (bool, error) {
	if c.Failure != nil {
		return false, c.Failure
	}

	return c.members[account], nil
}
