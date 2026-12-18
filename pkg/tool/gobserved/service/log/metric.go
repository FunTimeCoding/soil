package log

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
)

func (s *Service) Metric(
	x context.Context,
	instance string,
	query string,
) (*query_result.Result, error) {
	return guarded(
		s,
		x,
		instance,
		func(y context.Context, c face.LokiClient) (*query_result.Result, error) {
			return c.Query(y, query)
		},
	)
}
