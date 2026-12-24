package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Announce(
	sessionIdentifier string,
	name string,
	topic string,
	files string,
) {
	assert.NoError(
		o.t,
		o.Roster.Announce(o.t.Context(), sessionIdentifier, name, topic, files),
	)
}
