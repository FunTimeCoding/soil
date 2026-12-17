package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) MustTargets(x context.Context) v1.TargetsResult {
	result, e := c.Targets(x)
	errors.PanicOnError(e)

	return result
}
