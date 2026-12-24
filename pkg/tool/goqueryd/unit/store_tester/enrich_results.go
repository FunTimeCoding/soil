package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) EnrichResults(
	results []result.Search,
	metadata map[string]string,
) []result.Search {
	o.t.Helper()
	r, e := o.Store.EnrichResults(o.t.Context(), results, metadata)
	assert.NoError(o.t, e)

	return r
}
