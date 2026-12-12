package cluster_type

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Type struct {
	Identifier int64
	Name       string
	Slug       string
	Raw        *netbox.ClusterType
}
