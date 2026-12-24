package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) InsertDocument(
	collection string,
	path string,
	title string,
	hash string,
	now string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.InsertDocument(
			o.t.Context(),
			collection,
			path,
			title,
			hash,
			now,
		),
	)
}
