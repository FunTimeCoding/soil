package mock_client

import "context"

func (c *Client) DeviceTagNames(
	_ context.Context,
	_ string,
) ([]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
