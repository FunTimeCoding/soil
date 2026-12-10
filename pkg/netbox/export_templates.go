package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/export_template"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ExportTemplates(x context.Context) ([]*export_template.Template, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasExportTemplatesList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return export_template.NewSlice(result.Results), nil
}
