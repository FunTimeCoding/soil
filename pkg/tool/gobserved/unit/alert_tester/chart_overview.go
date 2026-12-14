package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"time"
)

func (o *Tester) ChartOverview(
	query string,
	started time.Time,
) *overview.Service {
	o.t.Helper()
	fired := FiringAlert(
		"alfa",
		"Bravo",
		map[string]string{"instance": "charlie"},
	)
	fired.Start = &started
	o.Alfa().Alertmanager.Add(fired)
	o.Alfa().Prometheus.SeedRule(ChartRule("Bravo", query))
	result := o.Overview(mock_notifier.New(), "alfa")
	assert.Count(o.t, 0, result.Refresh(o.t.Context()))

	return result
}
