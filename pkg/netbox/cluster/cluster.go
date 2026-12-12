package cluster

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

type Cluster struct {
	Identifier int64
	Name       string
	Raw        *netbox.Cluster
}
