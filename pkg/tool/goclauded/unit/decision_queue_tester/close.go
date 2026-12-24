package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Close(session string) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.store.Store.UpdateFields(
			o.t.Context(),
			session,
			map[string]any{constant.CloseTimeColumn: o.store.Clock()()},
		),
	)
}
