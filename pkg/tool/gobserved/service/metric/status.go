package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/prometheus/client_golang/api/prometheus/v1"
)

func (s *Service) Status(
	x context.Context,
	instance string,
) (v1.RuntimeinfoResult, error) {
	return guarded(
		s,
		x,
		instance,
		func(c face.PrometheusClient) (v1.RuntimeinfoResult, error) {
			return c.Status(x)
		},
	)
}
