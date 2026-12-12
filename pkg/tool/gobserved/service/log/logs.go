package log

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
)

func (s *Service) Logs(
	x context.Context,
	instance string,
	query string,
	start string,
	end string,
	limit int,
) ([]*message.Message, error) {
	from, to, e := s.window(start, end)

	if e != nil {
		return nil, e
	}

	return guarded(
		s,
		x,
		instance,
		func(c face.LokiClient) ([]*message.Message, error) {
			v, _, f := c.QueryRange(query, from, to, limit)

			return v, f
		},
	)
}
