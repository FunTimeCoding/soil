package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_bay_template"
)

func (c *Client) DeviceBayTemplates(context.Context) ([]*device_bay_template.Template, error) {
	return nil, c.Failure
}
