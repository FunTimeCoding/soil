package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/exec_result"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (s *Service) Execute(
	x context.Context,
	clusterName string,
	q request.Exec,
) (*exec_result.Result, error) {
	if q.Name == "" {
		return nil, validation.New("name is required")
	}

	if q.Namespace == "" {
		return nil, validation.New("namespace is required")
	}

	if len(q.Command) == 0 {
		return nil, validation.New("command is required")
	}

	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (*exec_result.Result, error) {
			return c.Execute(x, q)
		},
	)
}
