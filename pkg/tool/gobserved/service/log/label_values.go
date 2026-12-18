package log

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
)

func (s *Service) LabelValues(
	x context.Context,
	instance string,
	label string,
	since string,
) ([]string, error) {
	from, to, e := s.window(since, "")

	if e != nil {
		return nil, e
	}

	return guarded(
		s,
		x,
		instance,
		func(y context.Context, c face.LokiClient) ([]string, error) {
			return c.LabelValues(y, from, to, label)
		},
	)
}
