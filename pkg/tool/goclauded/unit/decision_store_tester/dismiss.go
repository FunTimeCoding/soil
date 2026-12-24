package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Dismiss(
	identifier uint,
	state constant.State,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.DismissDecision(o.t.Context(), identifier, state),
	)
}
