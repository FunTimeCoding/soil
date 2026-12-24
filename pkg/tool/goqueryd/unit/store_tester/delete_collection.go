package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) DeleteCollection(name string) bool {
	o.t.Helper()
	result, e := o.Store.DeleteCollection(o.t.Context(), name)
	assert.NoError(o.t, e)

	return result
}
