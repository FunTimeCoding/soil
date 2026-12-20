package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/certificate_detail"
)

func (s *Service) Certificate(
	x context.Context,
	clusterName string,
	name string,
	namespace string,
	unfiltered bool,
) (*certificate_detail.Detail, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (*certificate_detail.Detail, error) {
			return c.Certificate(x, name, namespace, unfiltered)
		},
	)
}
