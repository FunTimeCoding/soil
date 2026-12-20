package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
)

func guardedError(
	s *Service,
	x context.Context,
	clusterName string,
	f func(*cluster_client.Client) error,
) error {
	_, e := guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (struct{}, error) {
			return struct{}{}, f(c)
		},
	)

	return e
}
