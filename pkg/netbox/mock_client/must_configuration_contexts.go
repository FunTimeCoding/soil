package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
)

func (c *Client) MustConfigurationContexts(x context.Context) []*configuration_context.Context {
	result, e := c.ConfigurationContexts(x)
	errors.PanicOnError(e)

	return result
}
