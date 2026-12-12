package log

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/moment"
	"time"
)

func (s *Service) window(
	start string,
	end string,
) (time.Time, time.Time, error) {
	now := s.clock()
	from := now.Add(-constant.LogDefaultSpan)
	var e error

	if start != "" {
		if from, e = moment.Parse(start, now); e != nil {
			return time.Time{}, time.Time{}, validation.New(
				"invalid start: %s",
				e,
			)
		}
	}

	to := now

	if end != "" {
		if to, e = moment.Parse(end, now); e != nil {
			return time.Time{}, time.Time{}, validation.New(
				"invalid end: %s",
				e,
			)
		}
	}

	return from, to, nil
}
