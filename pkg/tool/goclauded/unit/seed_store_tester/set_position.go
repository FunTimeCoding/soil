package seed_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) SetPosition(
	identifier uint,
	target int,
) {
	o.t.Helper()
	assert.NoError(o.t, o.Store.SetPosition(o.t.Context(), identifier, target))
}
