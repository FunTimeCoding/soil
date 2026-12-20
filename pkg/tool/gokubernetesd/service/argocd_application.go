package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/argocd_detail"
)

func (s *Service) ArgocdApplication(
	x context.Context,
	clusterName string,
	name string,
	unfiltered bool,
) (*argocd_detail.Detail, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (*argocd_detail.Detail, error) {
			return c.ArgocdApplication(x, name, unfiltered)
		},
	)
}
