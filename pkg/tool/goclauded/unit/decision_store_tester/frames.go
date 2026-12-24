package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_frame"
)

func (o *Tester) Frames(session string) []*decision_frame.Frame {
	o.t.Helper()
	result, e := o.Store.DecisionFrames(o.t.Context(), session)
	assert.NoError(o.t, e)

	return result
}
