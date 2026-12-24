package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Announce(
	name string,
	topic string,
	files string,
) {
	assert.NoError(o.t, o.Store.Announce(o.t.Context(), name, topic, files))
}
