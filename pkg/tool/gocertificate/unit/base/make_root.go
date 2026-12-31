package base

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) MakeRoot() string {
	o.t.Helper()
	_, failure, code := o.Run("", RootArgument()...)
	assert.String(o.t, "", failure)
	assert.Integer(o.t, 0, code)

	return o.Key.String()
}
