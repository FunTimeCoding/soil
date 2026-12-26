package cluster_set

import "github.com/funtimecoding/soil/pkg/kubernetes/client"

func (s *Set) members() []*client.Client {
	if len(s.clusters) == 0 {
		return []*client.Client{s.Client}
	}

	return s.clusters
}
