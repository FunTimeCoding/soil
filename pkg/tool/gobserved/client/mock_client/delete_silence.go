package mock_client

import "context"

func (c *Client) DeleteSilence(
	_ context.Context,
	instance string,
	identifier string,
) error {
	c.Instances = append(c.Instances, instance)
	c.Asked = append(c.Asked, identifier)

	return c.Failure
}
