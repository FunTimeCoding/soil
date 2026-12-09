package mock_client

import "context"

func (c *Client) SearchKeys(
	_ context.Context,
	_ string,
	_ ...any,
) ([]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	result := []string{}

	for _, i := range c.Issues {
		result = append(result, i.Key)
	}

	return result, nil
}
