package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/overview"
	"time"
)

func (o *Tester) LabelledOverview(labels map[string]string) *overview.Service {
	o.t.Helper()
	fired := FiringAlert("alfa", "Bravo", labels)
	started := ChartNow().Add(-10 * time.Minute)
	fired.Start = &started
	o.Alfa().Alertmanager.Add(fired)
	result := o.Overview(mock_notifier.New(), "alfa")
	assert.Count(o.t, 0, result.Refresh(o.t.Context()))

	return result
}
