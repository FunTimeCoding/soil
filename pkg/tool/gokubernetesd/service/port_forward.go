package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/request"
)

func (s *Service) PortForward(
	x context.Context,
	clusterName string,
	q request.PortForward,
) (*port_forward.Forward, error) {
	if q.ResourceType == "" {
		return nil, validation.New("resourceType is required")
	}

	if q.Name == "" {
		return nil, validation.New("name is required")
	}

	if q.LocalPort <= 0 {
		return nil, validation.New("localPort is required")
	}

	if q.TargetPort <= 0 {
		return nil, validation.New("targetPort is required")
	}

	plural, okay := constant.PortForwardResource[q.ResourceType]

	if !okay {
		return nil, validation.New(
			"unsupported resource type for port forward: %s (use pod or service)",
			q.ResourceType,
		)
	}

	return guarded(
		s,
		x,
		clusterName,
		func(c *cluster_client.Client) (*port_forward.Forward, error) {
			return s.launchForward(c, q, plural)
		},
	)
}
