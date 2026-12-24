package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ResolveContext(
	collection string,
	filePath string,
) string {
	o.t.Helper()
	result, e := o.Store.ResolveContext(o.t.Context(), collection, filePath)
	assert.NoError(o.t, e)

	return result
}
