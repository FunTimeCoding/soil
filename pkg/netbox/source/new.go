package source

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.DataSource) *Source {
	return &Source{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
