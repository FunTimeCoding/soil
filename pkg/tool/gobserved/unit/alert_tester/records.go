package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/migrate"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
)

func (o *Tester) Records() *store.Store {
	o.t.Helper()

	if o.records == nil {
		d := lite.NewMemory()
		o.t.Cleanup(func() { relational.CloseMapper(d) })
		migrate.AutoMigrate(d.WithContext(o.t.Context()))
		o.records = store.New(d)
	}

	return o.records
}
