package mock_client

import "time"

func (c *Client) SeriesLabels(
	match string,
	_ time.Time,
	_ time.Time,
) ([]map[string]string, error) {
	c.Asked = append(c.Asked, match)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.Series, nil
}
