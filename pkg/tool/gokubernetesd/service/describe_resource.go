package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/describe_result"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (s *Service) DescribeResource(
	x context.Context,
	clusterName string,
	q request.Describe,
) (*describe_result.Result, error) {
	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (*describe_result.Result, error) {
			return c.ResourceDescription(x, q)
		},
	)
}
