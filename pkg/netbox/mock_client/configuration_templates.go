package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_template"
)

func (c *Client) ConfigurationTemplates(context.Context) ([]*configuration_template.Template, error) {
	return nil, c.Failure
}
