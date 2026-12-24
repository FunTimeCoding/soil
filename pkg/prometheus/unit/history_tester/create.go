package history_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"time"
)

func (o *Tester) Create(count int) {
	o.t.Helper()

	for i := range count {
		assert.NoError(
			o.t,
			o.Store.Create(
				o.t.Context(),
				record.Record{
					Fingerprint: fmt.Sprintf("fingerprint-%d", i),
					Name:        "HypervisorUnreachable",
					Severity:    "warning",
					Start:       time.Now().Add(-time.Hour),
				},
			),
		)
	}
}
