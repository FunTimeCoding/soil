package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Channel(sessionIdentifier string) int {
	drained, e := o.Message.DrainImmediateQueue(
		o.t.Context(),
		sessionIdentifier,
		"",
	)
	assert.NoError(o.t, e)

	return len(drained)
}
