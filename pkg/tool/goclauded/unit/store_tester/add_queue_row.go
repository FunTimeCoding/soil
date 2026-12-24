package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) AddQueueRow(
	callsign any,
	body string,
	created string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.Database(o.t.Context()).Exec(
			`INSERT INTO queue (callsign, kind, body, consumed, create_time)
			VALUES (?, 'message', ?, 0, ?)`,
			callsign,
			body,
			created,
		).Error,
	)
}
