package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (o *Tester) Decisions(session string) []*decision.Decision {
	o.t.Helper()
	result, e := o.Service.Decisions(o.t.Context(), session)
	assert.NoError(o.t, e)

	return result
}
