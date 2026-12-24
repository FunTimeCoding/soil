package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) GetSourceType(
	collection string,
	pathPrefix string,
) string {
	o.t.Helper()
	result, e := o.Store.GetSourceType(o.t.Context(), collection, pathPrefix)
	assert.NoError(o.t, e)

	return result
}
