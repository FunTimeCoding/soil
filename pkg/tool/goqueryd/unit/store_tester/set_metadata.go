package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) SetMetadata(
	collection string,
	path string,
	metadata map[string][]string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.SetMetadata(o.t.Context(), collection, path, metadata),
	)
}
