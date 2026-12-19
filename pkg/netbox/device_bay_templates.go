package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_bay_template"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) DeviceBayTemplates(x context.Context) ([]*device_bay_template.Template, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.DeviceBayTemplate, bool, error) {
			result, _, f := c.client.DcimAPI.DcimDeviceBayTemplatesList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return device_bay_template.NewSlice(rows), nil
}
