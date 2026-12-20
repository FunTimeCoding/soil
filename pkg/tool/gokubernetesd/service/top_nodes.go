package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (s *Service) TopNodes(
	x context.Context,
	clusterName string,
) ([]response.NodeMetrics, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) ([]response.NodeMetrics, error) {
			return c.TopNodes(x)
		},
	)
}
