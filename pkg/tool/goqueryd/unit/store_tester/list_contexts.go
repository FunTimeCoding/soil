package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) ListContexts() []result.ContextEntry {
	o.t.Helper()
	r, e := o.Store.ListContexts(o.t.Context())
	assert.NoError(o.t, e)

	return r
}
