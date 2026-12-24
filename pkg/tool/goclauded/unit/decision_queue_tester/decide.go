package decision_queue_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Decide(
	identifier uint,
	kind constant.InputKind,
	value string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Service.Decide(o.t.Context(), identifier, kind, value),
	)
}
