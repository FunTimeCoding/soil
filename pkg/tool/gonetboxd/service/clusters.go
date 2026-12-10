package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Clusters(x context.Context) ([]*cluster.Cluster, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*cluster.Cluster, error) {
			return s.client.Clusters(y)
		},
	)
}
