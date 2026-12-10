package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/target"
)

func (s *Service) Directory(
	x context.Context,
	instance string,
) ([]*target.Target, error) {
	return guarded(
		s,
		x,
		instance,
		func(c face.PrometheusClient) ([]*target.Target, error) {
			return s.buildDirectory(x, c)
		},
	)
}
