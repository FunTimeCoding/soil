package seed_tracker_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Reorder(identifiers []uint) {
	o.t.Helper()
	assert.NoError(o.t, o.Service.Reorder(o.t.Context(), identifiers))
}
