package mock_client

import "time"

func (c *Client) Labels(
	_ time.Time,
	_ time.Time,
) ([]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Names, nil
}
