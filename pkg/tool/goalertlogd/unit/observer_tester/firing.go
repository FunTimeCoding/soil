package observer_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Firing() int {
	o.t.Helper()
	result, e := o.Service.Status(o.t.Context())
	assert.NoError(o.t, e)

	return result.Firing
}
