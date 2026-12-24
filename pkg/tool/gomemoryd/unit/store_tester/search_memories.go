package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) SearchMemories(
	query string,
	limit int,
	memoryType string,
	tag string,
	scope string,
) []memory_record.SearchResult {
	o.t.Helper()
	result, e := o.Store.SearchMemories(
		o.t.Context(),
		query,
		limit,
		memoryType,
		tag,
		scope,
	)
	assert.NoError(o.t, e)

	return result
}
