package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) read(
	x context.Context,
	instance string,
	f *alert_filter.Filter,
	r *rule_list.List,
) ([]*alert.Alert, *statistic.Statistic, error) {
	p, e := s.pool.Client(instance)

	if e != nil {
		return nil, nil, e
	}

	o := advanced_option.New()
	o.All = true
	var v []*alert.Alert
	var t *statistic.Statistic
	g := p.AlertmanagerGuard().Attempt(
		x,
		func(y context.Context) error {
			var h error
			v, t, h = p.Alertmanager().Alerts(y, o, f, r)

			return h
		},
	)

	return v, t, g
}
