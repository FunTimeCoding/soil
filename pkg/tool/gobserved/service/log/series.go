package log

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func (s *Service) Series(
	x context.Context,
	instance string,
	match string,
	since string,
) ([]map[string]string, error) {
	from, to, e := s.window(since, "")

	if e != nil {
		return nil, e
	}

	return guarded(
		s,
		x,
		instance,
		func(y context.Context, c face.LokiClient) ([]map[string]string, error) {
			return c.SeriesLabels(y, match, from, to)
		},
	)
}
