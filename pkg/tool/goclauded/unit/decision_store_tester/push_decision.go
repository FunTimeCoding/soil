package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func (o *Tester) PushDecision(
	session string,
	prompt string,
	defaultAction string,
	labels []string,
	frames []string,
) *decision.Decision {
	o.t.Helper()
	result, e := o.Store.PushDecision(
		o.t.Context(),
		session,
		prompt,
		defaultAction,
		labels,
		frames,
	)
	assert.NoError(o.t, e)

	return result
}
