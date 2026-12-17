package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) MustSeries(x context.Context) v1.TSDBResult {
	result, e := c.Series(x)
	errors.PanicOnError(e)

	return result
}
