package intercept_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (o *Tester) CleanerTab() string {
	o.t.Helper()
	x := o.t.Context()
	result, e := o.Client.CreateTab(x, true)
	assert.FatalOnError(o.t, e)
	o.intercept, e = o.Client.AddIntercept(x, result)
	assert.FatalOnError(o.t, e)
	go func() {
		for v := range o.blocked {
			if v.Context == result {
				errors.LogOnError(o.Client.ProvideBlank(x, v.Request.Request))
			}
		}
	}()

	return result
}
