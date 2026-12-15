package history_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"
	"time"
)

func (o *Tester) Observe(
	instance string,
	at time.Time,
	alerts ...*alert.Alert,
) *outcome.Outcome {
	o.t.Helper()
	result, e := o.Recorder.Observe(instance, alerts, at)
	assert.FatalOnError(o.t, e)

	return result
}
