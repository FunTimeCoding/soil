package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) ResolveSourceType(
	collection string,
	documentPath string,
) string {
	o.t.Helper()
	result, e := o.Store.ResolveSourceType(
		o.t.Context(),
		collection,
		documentPath,
	)
	assert.NoError(o.t, e)

	return result
}
