package decision_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Bump(identifier uint) {
	o.t.Helper()
	assert.NoError(o.t, o.Store.BumpDecision(o.t.Context(), identifier))
}
