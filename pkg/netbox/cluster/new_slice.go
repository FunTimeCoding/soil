package cluster

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func NewSlice(v []netbox.Cluster) []*Cluster {
	var result []*Cluster

	for _, e := range v {
		result = append(result, New(&e))
	}

	return result
}
