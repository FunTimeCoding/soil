package mock_client

import "context"

func (c *Client) Equip(
	_ context.Context,
	key string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	c.gear.Equipped["weapon"] = key

	return nil
}
