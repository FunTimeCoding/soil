package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

func (s *Service) QueryWindow(
	x context.Context,
	instance string,
	query string,
	start time.Time,
	end time.Time,
	step time.Duration,
) (*query_result.Result, error) {
	return guarded(
		s,
		x,
		instance,
		func(c face.PrometheusClient) (*query_result.Result, error) {
			return c.QueryRange(
				x,
				query,
				v1.Range{Start: start, End: end, Step: step},
			)
		},
	)
}
