package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ReleaseCallsign(callsign string) {
	assert.NoError(o.t, o.Store.ReleaseCallsign(o.t.Context(), callsign))
}
