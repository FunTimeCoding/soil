package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (o *Tester) TurnCount(
	identifier uint,
	author constant.Author,
) int64 {
	o.t.Helper()
	result, e := o.Store.DecisionTurnCount(o.t.Context(), identifier, author)
	assert.NoError(o.t, e)

	return result
}
