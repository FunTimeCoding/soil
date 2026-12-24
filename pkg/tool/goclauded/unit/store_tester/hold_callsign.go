package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) HoldCallsign(
	sessionIdentifier string,
	callsign string,
) {
	o.EnsureSession(sessionIdentifier)
	assert.NoError(
		o.t,
		o.Store.UpdateFields(
			o.t.Context(),
			sessionIdentifier,
			map[string]any{"name": callsign, constant.Callsign: callsign},
		),
	)
}
