package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ContentCount() int {
	o.t.Helper()
	result, e := o.Store.ContentCount(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
