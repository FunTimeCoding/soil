package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) AddSession(
	identifier string,
	name string,
	callsign any,
	started string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.Database(o.t.Context()).Exec(
			`INSERT INTO session (identifier, name, callsign, start_time)
			VALUES (?, ?, ?, ?)`,
			identifier,
			name,
			callsign,
			started,
		).Error,
	)
}
