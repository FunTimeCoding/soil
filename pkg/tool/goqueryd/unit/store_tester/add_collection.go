package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) AddCollection(
	name string,
	path string,
	pattern string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.AddCollection(o.t.Context(), name, path, pattern),
	)
}
