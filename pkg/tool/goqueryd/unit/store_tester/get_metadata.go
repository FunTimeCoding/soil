package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) GetMetadata(documentIdentifier int) map[string][]string {
	o.t.Helper()
	result, e := o.Store.GetMetadata(o.t.Context(), documentIdentifier)
	assert.NoError(o.t, e)

	return result
}
