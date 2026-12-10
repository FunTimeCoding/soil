package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/export_template"
)

func (c *Client) ExportTemplates(context.Context) ([]*export_template.Template, error) {
	return nil, c.Failure
}
