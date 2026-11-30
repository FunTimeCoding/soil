package intercept_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) FirstTab() string {
	o.t.Helper()
	contexts, e := o.Client.Tree()
	assert.FatalOnError(o.t, e)

	return contexts[0].Identifier
}
