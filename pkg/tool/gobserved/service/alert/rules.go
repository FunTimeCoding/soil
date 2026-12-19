package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) rules(
	x context.Context,
	instance string,
) (*rule_list.List, error) {
	p, e := s.prometheus.Client(instance)

	if e != nil {
		return nil, e
	}

	return instance_client.Guarded(
		x,
		p,
		func(y context.Context, c face.PrometheusClient) (*rule_list.List, error) {
			return c.Rules(y)
		},
	)
}
