package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
)

func (s *Service) RolloutRestart(
	x context.Context,
	clusterName string,
	resourceType string,
	name string,
	namespace string,
) error {
	return guardedError(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) error {
			return c.RolloutRestart(x, resourceType, name, namespace)
		},
	)
}
