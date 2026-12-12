package cluster_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.ClusterType) *Type {
	return &Type{
		Identifier: v.GetId(),
		Name:       v.GetName(),
		Slug:       v.GetSlug(),
		Raw:        v,
	}
}
