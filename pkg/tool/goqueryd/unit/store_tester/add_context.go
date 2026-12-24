package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) AddContext(
	collection string,
	pathPrefix string,
	description string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.AddContext(o.t.Context(), collection, pathPrefix, description),
	)
}
