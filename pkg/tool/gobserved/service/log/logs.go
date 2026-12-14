package log

import (
	"context"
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

	return s.LogsWindow(x, instance, query, from, to, limit)
}
