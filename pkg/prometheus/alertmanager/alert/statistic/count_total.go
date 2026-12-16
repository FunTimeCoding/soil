package statistic

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"

func (s *Statistic) CountTotal(v []*alert.Alert) *Statistic {
	s.Total = len(v)

	return s
}
