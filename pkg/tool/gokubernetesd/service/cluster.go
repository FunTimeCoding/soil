package service

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
)

func (s *Service) Cluster(name string) (*cluster_client.Client, error) {
	c, okay := s.clusters[name]

	if !okay {
		return nil, not_found.New(constant.ClusterKind, name)
	}

	return c, nil
}
