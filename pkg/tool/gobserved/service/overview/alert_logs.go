package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"time"
)

func (s *Service) AlertLogs(
	x context.Context,
	fingerprint string,
	now time.Time,
) (*alert_log.Logs, error) {
	a, instance := s.Current().FindAlert(fingerprint)

	if a == nil {
		return nil, not_found.New(constant.ChartAlertKind, fingerprint)
	}

	start := chartStart(a.Start, now)
	result := alert_log.New()

	if q, named := eventSelector(a.Labels); named {
		result.Named = true
		v, e := s.log.LogsWindow(
			x,
			instance,
			q,
			start,
			now,
			constant.AlertEventCap,
		)

		if e != nil {
			return nil, e
		}

		result.Events = fold(newest(v))
	}

	if q, named := lineSelector(a.Labels); named {
		result.Pod = true
		v, e := s.log.LogsWindow(
			x,
			instance,
			q,
			start,
			now,
			constant.AlertLineCap,
		)

		if e != nil {
			return nil, e
		}

		result.Lines = lines(newest(v))
	}

	return result, nil
}
