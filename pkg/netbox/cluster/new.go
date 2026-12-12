package cluster

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func New(v *netbox.Cluster) *Cluster {
	return &Cluster{Identifier: v.GetId(), Name: v.GetName(), Raw: v}
}
