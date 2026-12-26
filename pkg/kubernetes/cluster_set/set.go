package cluster_set

import "github.com/funtimecoding/soil/pkg/kubernetes/client"

type Set struct {
	*client.Client
	clusters []*client.Client
}
