package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service_template"
)

func (c *Client) ServiceTemplates(x context.Context) ([]*service_template.Template, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ServiceTemplate, bool, error) {
			result, _, f := c.client.IpamAPI.IpamServiceTemplatesList(x).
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

	return service_template.NewSlice(rows), nil
}
