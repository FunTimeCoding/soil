package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) ListMemories(
	memoryType string,
	tag string,
	scope string,
	activeOnly bool,
) []memory_record.MemorySummary {
	o.t.Helper()
	result, e := o.Store.ListMemories(
		o.t.Context(),
		memoryType,
		tag,
		scope,
		activeOnly,
	)
	assert.NoError(o.t, e)

	return result
}
