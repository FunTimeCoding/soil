package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
)

func (s *Service) Directory(
	x context.Context,
	instance string,
) (*directory.Directory, error) {
	return guarded(
		s,
		x,
		instance,
		func(c face.PrometheusClient) (*directory.Directory, error) {
			return s.buildDirectory(x, c, instance)
		},
	)
}
