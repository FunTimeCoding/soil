package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"time"
)

func (s *Service) AlertCharts(
	x context.Context,
	fingerprint string,
	now time.Time,
) ([]*alert_chart.Chart, error) {
	o := s.Current()
	a, instance := o.FindAlert(fingerprint)
	r := o.RuleOf(fingerprint)

	if a == nil || r == nil {
		return nil, not_found.New(constant.ChartAlertKind, fingerprint)
	}

	start := chartStart(a.Start, now)
	result := []*alert_chart.Chart{}

	for _, c := range comparison.Read(r.Query) {
		v, e := s.chart(x, instance, c, a.Labels, start, now)

		if e != nil {
			return nil, e
		}

		result = append(result, v)
	}

	return result, nil
}
