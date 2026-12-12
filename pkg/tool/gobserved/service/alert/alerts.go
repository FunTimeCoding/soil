package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
)

func (s *Service) Alerts(
	x context.Context,
	instance string,
	f *alert_filter.Filter,
) ([]*alert.Alert, *statistic.Statistic, error) {
	r, e := s.rules(x, instance)

	if e != nil {
		return nil, nil, e
	}

	return s.read(x, instance, f, r)
}
