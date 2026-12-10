package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (c *Client) AddHost(
	_ context.Context,
	_ *request.Host,
) (string, error) {
	return "", c.Failure
}
