package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (o *Tester) UnpulsedInputs(session string) []*decision.Decision {
	o.t.Helper()
	result, e := o.Store.UnpulsedInputs(o.t.Context(), session)
	assert.NoError(o.t, e)

	return result
}
