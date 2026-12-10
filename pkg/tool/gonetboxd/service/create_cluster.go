package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cluster"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateCluster(
	x context.Context,
	name string,
	clusterType string,
	site string,
) (*cluster.Cluster, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*cluster.Cluster, error) {
			t, e := s.client.ClusterType(y, clusterType)

			if e != nil {
				return nil, e
			}

			i, e := s.client.Site(y, site)

			if e != nil {
				return nil, e
			}

			return s.client.CreateCluster(y, name, t, i)
		},
	)
}
