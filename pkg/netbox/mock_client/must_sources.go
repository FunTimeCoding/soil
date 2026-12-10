package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/source"
)

func (c *Client) MustSources(x context.Context) []*source.Source {
	result, e := c.Sources(x)
	errors.PanicOnError(e)

	return result
}
