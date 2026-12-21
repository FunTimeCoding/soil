package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Moment(
	sessionIdentifier string,
	name string,
	line string,
) {
	assert.NoError(
		o.t,
		o.Event.Moment(o.t.Context(), sessionIdentifier, name, line),
	)
}
