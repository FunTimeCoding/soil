package decision_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) MarkPulsed(session string) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.MarkInputsPulsed(o.t.Context(), session, o.clock.Now()),
	)
}
