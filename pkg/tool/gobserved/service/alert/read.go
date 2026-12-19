package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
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
	g := instance_client.Attempt(
		x,
		p,
		func(y context.Context, c face.AlertmanagerClient) error {
			var h error
			v, t, h = c.Alerts(y, o, f, r)

			return h
		},
	)

	return v, t, g
}
