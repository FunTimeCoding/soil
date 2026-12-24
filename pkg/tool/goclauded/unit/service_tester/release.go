package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Release(
	sessionIdentifier string,
	name string,
) {
	assert.NoError(
		o.t,
		o.Roster.Release(o.t.Context(), sessionIdentifier, name),
	)
}
