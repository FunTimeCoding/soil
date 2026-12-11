package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/paginate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func AlertResult(
	v []*alert.Alert,
	s *statistic.Statistic,
	limit int,
	offset int,
) *server.AlertResult {
	return &server.AlertResult{
		Alerts: paginate.Slice(Alerts(v), limit, offset),
		Total:  s.Total,
		Severity: server.SeverityCount{
			Critical:    s.Severity.Critical,
			Warning:     s.Severity.Warning,
			Information: s.Severity.Information,
		},
		State: server.StateCount{
			Active:     s.State.Active,
			Suppressed: s.State.Suppressed,
		},
	}
}
