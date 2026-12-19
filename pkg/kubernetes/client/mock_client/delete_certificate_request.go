package mock_client

import "context"

func (c *Client) DeleteCertificateRequest(
	_ context.Context,
	_ string,
	_ string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
