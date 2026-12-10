package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/request"
)

func (c *Client) AddHost(
	_ context.Context,
	_ *request.Host,
) (string, error) {
	if c.Failure != nil {
		return "", c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return "", e
	}

	return "", nil
}
