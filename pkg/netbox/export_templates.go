package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/export_template"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ExportTemplates(x context.Context) ([]*export_template.Template, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ExportTemplate, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasExportTemplatesList(x).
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

	return export_template.NewSlice(rows), nil
}
