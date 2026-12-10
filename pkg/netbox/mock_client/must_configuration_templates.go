package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_template"
)

func (c *Client) MustConfigurationTemplates(x context.Context) []*configuration_template.Template {
	result, e := c.ConfigurationTemplates(x)
	errors.PanicOnError(e)

	return result
}
