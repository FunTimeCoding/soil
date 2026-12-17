package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) MustStatus(x context.Context) v1.RuntimeinfoResult {
	result, e := c.Status(x)
	errors.PanicOnError(e)

	return result
}
