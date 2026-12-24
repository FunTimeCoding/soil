package seed_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"time"
)

func (o *Tester) UpsertSeed(
	name string,
	path string,
	contentHash string,
	content string,
	modifyTime time.Time,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.UpsertSeed(
			o.t.Context(),
			name,
			path,
			contentHash,
			content,
			modifyTime,
		),
	)
}
