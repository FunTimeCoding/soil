package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (s *Service) LogsAll(
	x context.Context,
	clusterName string,
	q request.Logs,
) ([]response.PodLog, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) ([]response.PodLog, error) {
			return c.AllLogs(x, q)
		},
	)
}
