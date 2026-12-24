package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) InsertEmbedding(
	hash string,
	sequence int,
	position int,
	vector []float32,
	now string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.InsertEmbedding(
			o.t.Context(),
			hash,
			sequence,
			position,
			vector,
			now,
		),
	)
}
