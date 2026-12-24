package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) SetSourceType(
	collection string,
	pathPrefix string,
	sourceType string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.SetSourceType(o.t.Context(), collection, pathPrefix, sourceType),
	)
}
