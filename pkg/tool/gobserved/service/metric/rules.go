package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
)

func (s *Service) Rules(
	x context.Context,
	instance string,
) ([]*rule.Rule, error) {
	return guarded(
		s,
		x,
		instance,
		func(c face.PrometheusClient) ([]*rule.Rule, error) {
			v, e := c.Rules(x)

			if e != nil {
				return nil, e
			}

			return v.Get(), nil
		},
	)
}
