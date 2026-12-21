package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/export_template"
)

func (c *Client) MustExportTemplates(x context.Context) []*export_template.Template {
	result, e := c.ExportTemplates(x)
	errors.Panic(e)

	return result
}
