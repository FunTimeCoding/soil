package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) SearchKeyword(
	query string,
	limit int,
	collection string,
	full bool,
	metadata map[string]string,
) []result.Search {
	o.t.Helper()
	found, e := o.Store.SearchKeyword(
		o.t.Context(),
		query,
		limit,
		collection,
		full,
		metadata,
	)
	assert.NoError(o.t, e)

	return found
}
