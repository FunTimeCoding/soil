package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (o *Tester) OpenDecisions(frameIdentifier uint) []*decision.Decision {
	o.t.Helper()
	result, e := o.Store.OpenDecisions(o.t.Context(), frameIdentifier)
	assert.NoError(o.t, e)

	return result
}
