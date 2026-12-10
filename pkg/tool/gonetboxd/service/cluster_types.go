package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ClusterTypes(x context.Context) ([]*cluster_type.Type, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*cluster_type.Type, error) {
			return s.client.ClusterTypes(y)
		},
	)
}
