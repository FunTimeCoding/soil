package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_bay_template"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceBayTemplates(x context.Context) ([]*device_bay_template.Template, error) {
	result, _, e := c.client.DcimAPI.DcimDeviceBayTemplatesList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return device_bay_template.NewSlice(result.Results), nil
}
