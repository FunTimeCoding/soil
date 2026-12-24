package service_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Update(
	sessionIdentifier string,
	name string,
	topic string,
	message string,
	files string,
) {
	assert.NoError(
		o.t,
		o.Roster.Update(
			o.t.Context(),
			sessionIdentifier,
			name,
			topic,
			message,
			files,
		),
	)
}
