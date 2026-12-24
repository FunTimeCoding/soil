package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) Decide(
	identifier uint,
	kind constant.InputKind,
	channel constant.InputChannel,
	value string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.Decide(o.t.Context(), identifier, kind, channel, value),
	)
}
