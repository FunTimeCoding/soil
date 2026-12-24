package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) CompleteTask(name string) string {
	result, e := o.Store.CompleteTask(o.t.Context(), name)
	assert.NoError(o.t, e)

	return result
}
