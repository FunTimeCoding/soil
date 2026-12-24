package decision_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_turn"
)

func (o *Tester) AddTurn(
	identifier uint,
	author constant.Author,
	content string,
) *decision_turn.Turn {
	o.t.Helper()
	result, e := o.Store.AddDecisionTurn(
		o.t.Context(),
		identifier,
		author,
		content,
	)
	assert.NoError(o.t, e)

	return result
}
