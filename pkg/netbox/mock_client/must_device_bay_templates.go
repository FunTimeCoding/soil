package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device_bay_template"
)

func (c *Client) MustDeviceBayTemplates(x context.Context) []*device_bay_template.Template {
	result, e := c.DeviceBayTemplates(x)
	errors.PanicOnError(e)

	return result
}
