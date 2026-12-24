package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Seat(
	session string,
	callsign string,
) {
	o.t.Helper()
	_, e := o.store.Store.EnsureSession(o.t.Context(), session)
	assert.NoError(o.t, e)
	assert.NoError(
		o.t,
		o.store.Store.UpdateFields(
			o.t.Context(),
			session,
			map[string]any{"name": callsign, constant.Callsign: callsign},
		),
	)
}
