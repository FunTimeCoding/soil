package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) GetMemoryHistory(identifier int64) []memory_record.Version {
	o.t.Helper()
	result, e := o.Store.GetMemoryHistory(o.t.Context(), identifier)
	assert.NoError(o.t, e)

	return result
}
