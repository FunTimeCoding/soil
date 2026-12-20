package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (s *Service) Certificates(
	x context.Context,
	clusterName string,
) ([]response.CertificateSummary, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) ([]response.CertificateSummary, error) {
			return c.Certificates(x)
		},
	)
}
