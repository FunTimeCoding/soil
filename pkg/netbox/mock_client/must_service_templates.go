package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/service_template"
)

func (c *Client) MustServiceTemplates(x context.Context) []*service_template.Template {
	result, e := c.ServiceTemplates(x)
	errors.PanicOnError(e)

	return result
}
