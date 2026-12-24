package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) GetMemory(identifier int64) *memory_record.Memory {
	o.t.Helper()
	m, e := o.Store.GetMemory(o.t.Context(), identifier)
	assert.NoError(o.t, e)

	return m
}
