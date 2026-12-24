package history_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"sync"
	"time"
)

func (o *Tester) ObserveTogether(
	times int,
	instance string,
	at time.Time,
	alerts ...*alert.Alert,
) {
	o.t.Helper()
	failures := make(chan error, times)
	var group sync.WaitGroup

	for range times {
		group.Go(
			func() {
				_, e := o.Recorder.Observe(o.t.Context(), instance, alerts, at)
				failures <- e
			},
		)
	}

	group.Wait()
	close(failures)

	for e := range failures {
		assert.NoError(o.t, e)
	}
}
