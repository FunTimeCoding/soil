package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) DeleteDocument(
	collection string,
	path string,
) bool {
	o.t.Helper()
	result, e := o.Store.DeleteDocument(o.t.Context(), collection, path)
	assert.NoError(o.t, e)

	return result
}
