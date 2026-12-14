package metric

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/moment"
	"time"
)

func (s *Service) QueryRange(
	x context.Context,
	instance string,
	query string,
	start string,
	end string,
	step time.Duration,
) (*query_result.Result, error) {
	now := s.clock()
	from, e := moment.Parse(start, now)

	if e != nil {
		return nil, validation.New("invalid start: %s", e)
	}

	to := now

	if end != "" {
		if to, e = moment.Parse(end, now); e != nil {
			return nil, validation.New("invalid end: %s", e)
		}
	}

	return s.QueryWindow(x, instance, query, from, to, step)
}
