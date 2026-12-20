package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (s *Service) Logs(
	x context.Context,
	clusterName string,
	q request.Logs,
) (string, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (string, error) { return c.Logs(x, q) },
	)
}
