package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (o *Tester) PendingEmbeddings() []record.PendingDocument {
	o.t.Helper()
	result, e := o.Store.PendingEmbeddings(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
