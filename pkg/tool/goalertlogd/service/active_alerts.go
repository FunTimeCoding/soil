package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) activeAlerts(x context.Context) ([]*alert.Alert, error) {
	var result []*alert.Alert
	e := s.guard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			result, _, f = s.alertmanager.Alerts(
				y,
				advanced_option.New(),
				alert_filter.New(),
				rule_list.New(),
			)

			return f
		},
	)

	return result, e
}
