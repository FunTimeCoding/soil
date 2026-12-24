package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/index"
)

func (o *Tester) Index(collection string) *index.Index {
	o.t.Helper()
	result, e := o.Store.Index(o.t.Context(), collection)
	assert.NoError(o.t, e)

	return result
}
