package log

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"time"
)

func (s *Service) LogsWindow(
	x context.Context,
	instance string,
	query string,
	start time.Time,
	end time.Time,
	limit int,
) ([]*message.Message, error) {
	return guarded(
		s,
		x,
		instance,
		func(y context.Context, c face.LokiClient) ([]*message.Message, error) {
			v, _, f := c.QueryRange(y, query, start, end, limit)

			return v, f
		},
	)
}
