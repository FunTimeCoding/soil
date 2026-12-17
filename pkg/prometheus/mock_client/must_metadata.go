package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (c *Client) MustMetadata(x context.Context, metric string) map[string][]v1.Metadata {
	result, e := c.Metadata(x, metric)
	errors.PanicOnError(e)

	return result
}
