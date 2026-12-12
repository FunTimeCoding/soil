package alert

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) Firing(
	x context.Context,
	instance string,
) ([]*alert.Alert, error) {
	r, e := s.rules(x, instance)

	if e != nil {
		r = rule_list.New()
	}

	f := alert_filter.New()
	f.Filter = []string{
		fmt.Sprintf(
			"%s!=%q",
			prometheusConstant.SeverityLabel,
			prometheusConstant.NoneSeverity,
		),
	}
	v, _, g := s.read(x, instance, f, r)

	return v, g
}
