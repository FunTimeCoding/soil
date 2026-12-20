package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (s *Service) PatchResource(
	x context.Context,
	clusterName string,
	q request.Patch,
) error {
	return guardedError(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) error { return c.PatchResource(x, q) },
	)
}
