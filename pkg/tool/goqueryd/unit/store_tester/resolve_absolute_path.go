package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ResolveAbsolutePath(
	collection string,
	relativePath string,
) string {
	o.t.Helper()
	result, e := o.Store.ResolveAbsolutePath(
		o.t.Context(),
		collection,
		relativePath,
	)
	assert.NoError(o.t, e)

	return result
}
