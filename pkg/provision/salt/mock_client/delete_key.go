package mock_client

import "context"

func (c *Client) DeleteKey(
	_ context.Context,
	minion string,
) ([]string, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return []string{minion}, nil
}
