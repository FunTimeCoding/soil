package seed_store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) RemoveMissing(paths []string) {
	o.t.Helper()
	assert.NoError(o.t, o.Store.RemoveMissing(o.t.Context(), paths))
}
