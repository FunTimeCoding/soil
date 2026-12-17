package mock_client

import "context"

func (c *Client) Embedding(
	x context.Context,
	_ string,
	_ string,
) ([]float64, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.DoubleVector, nil
}
