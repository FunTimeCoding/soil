package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (c *Client) SetHost(
	_ context.Context,
	_ string,
	_ *request.Host,
) error {
	return c.Failure
}
