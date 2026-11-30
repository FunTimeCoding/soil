package intercept_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Release() {
	o.t.Helper()
	assert.FatalOnError(o.t, o.Client.RemoveIntercept(o.intercept))
}
