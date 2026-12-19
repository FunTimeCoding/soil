package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
)

func (o *Tester) Alerts(name string) []record.Record {
	o.t.Helper()
	result, e := o.Service.Alerts(record_query.New().Name(name))
	assert.FatalOnError(o.t, e)

	return result
}
