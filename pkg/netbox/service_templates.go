package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service_template"
)

func (c *Client) ServiceTemplates(x context.Context) ([]*service_template.Template, error) {
	result, _, e := c.client.IpamAPI.IpamServiceTemplatesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service_template.NewSlice(result.Results), nil
}
