package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Service) AlertHistory(
	x context.Context,
	fingerprint string,
	now time.Time,
) (*alert_history.History, error) {
	a, instance := s.Current().FindAlert(fingerprint)

	if a == nil {
		return nil, not_found.New(constant.ChartAlertKind, fingerprint)
	}

	r, statusFailure := s.metric.Status(x, instance)
	start := historyStart(r, statusFailure, now)
	step := historyStep(start, now)
	v, e := s.metric.QueryWindow(
		x,
		instance,
		historyQuery(a.Name, step),
		start,
		now,
		step,
	)

	if e != nil {
		return nil, e
	}

	result := alert_history.New(a.Severity, start, now)
	matrix, _ := v.Value.(model.Matrix)
	result.Episodes = episodes(matrix, a.Labels, step, now)

	return result, nil
}
