package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Prune() int64 {
	o.t.Helper()
	result, e := o.Service().Prune(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
