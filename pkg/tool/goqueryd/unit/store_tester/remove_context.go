package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) RemoveContext(
	collection string,
	pathPrefix string,
) bool {
	o.t.Helper()
	result, e := o.Store.RemoveContext(o.t.Context(), collection, pathPrefix)
	assert.NoError(o.t, e)

	return result
}
