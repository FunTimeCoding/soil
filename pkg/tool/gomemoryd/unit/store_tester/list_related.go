package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) ListRelated(identifier int64) []memory_record.Related {
	o.t.Helper()
	result, e := o.Store.ListRelated(o.t.Context(), identifier)
	assert.NoError(o.t, e)

	return result
}
