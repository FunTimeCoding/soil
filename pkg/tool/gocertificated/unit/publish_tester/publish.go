package publish_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Publish() string {
	o.t.Helper()
	commit, _, e := o.Service.Publish(o.t.Context())
	assert.NoError(o.t, e)

	return commit
}
