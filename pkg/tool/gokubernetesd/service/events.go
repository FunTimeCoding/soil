package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/response"
)

func (s *Service) Events(
	x context.Context,
	clusterName string,
	q request.Events,
) ([]response.EventEntry, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) ([]response.EventEntry, error) {
			return s.clusterEvents(x, c, clusterName, q)
		},
	)
}
