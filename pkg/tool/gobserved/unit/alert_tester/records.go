package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
)

func (o *Tester) Records() *store.Store {
	o.t.Helper()

	if o.records == nil {
		d := lite.NewMemory()
		o.t.Cleanup(func() { relational.CloseMapper(d) })
		o.records = store.New(d)
	}

	return o.records
}
