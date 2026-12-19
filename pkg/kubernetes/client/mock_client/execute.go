package mock_client

import (
	"context"
	"io"
)

func (c *Client) Execute(
	_ context.Context,
	_ io.Writer,
	_ io.Writer,
	_ string,
	_ string,
	_ string,
	_ ...string,
) error {
	return c.Failure
}
