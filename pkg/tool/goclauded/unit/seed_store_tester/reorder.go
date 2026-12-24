package seed_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Reorder(identifiers []uint) {
	o.t.Helper()
	assert.NoError(o.t, o.Store.Reorder(o.t.Context(), identifiers))
}
