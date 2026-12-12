package export_template

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ExportTemplate) *Template {
	return &Template{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
