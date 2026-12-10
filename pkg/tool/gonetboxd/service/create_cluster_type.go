package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster_type"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateClusterType(
	x context.Context,
	name string,
) (*cluster_type.Type, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*cluster_type.Type, error) {
			return s.client.CreateClusterType(y, name)
		},
	)
}
