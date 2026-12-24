package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
)

func (o *Tester) ListSummaries() []summary.Summary {
	o.t.Helper()
	result, e := o.Store.ListSummaries(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
