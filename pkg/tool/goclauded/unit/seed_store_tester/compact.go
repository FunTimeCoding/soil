package seed_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Compact() {
	o.t.Helper()
	assert.NoError(o.t, o.Store.Compact(o.t.Context()))
}
