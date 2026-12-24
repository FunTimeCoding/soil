package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) InsertContent(
	hash string,
	content string,
	now string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.InsertContent(o.t.Context(), hash, content, now),
	)
}
