package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (s *Service) ArgocdApplications(
	x context.Context,
	clusterName string,
) ([]response.ArgocdSummary, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) ([]response.ArgocdSummary, error) {
			return c.ArgocdApplications(x)
		},
	)
}
