package mock_client

import "time"

func (c *Client) LabelValues(
	_ time.Time,
	_ time.Time,
	label string,
) ([]string, error) {
	c.Asked = append(c.Asked, label)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Names, nil
}
