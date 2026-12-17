package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence/matcher"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (s *Service) matched(
	x context.Context,
	c face.AlertmanagerClient,
	v []*silence.Silence,
) ([]*silence.Silence, error) {
	if len(v) == 0 {
		return v, nil
	}

	o := advanced_option.New()
	o.All = true
	a, _, e := c.Alerts(x, o, alert_filter.New(), rule_list.New())

	if e != nil {
		return nil, e
	}

	t := s.clock()

	for _, n := range v {
		n.Matching = len(matcher.Matches(n, a, t))
	}

	return v, nil
}
