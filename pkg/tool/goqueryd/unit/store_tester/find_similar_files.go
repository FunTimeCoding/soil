package store_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) FindSimilarFiles(
	query string,
	limit int,
) []string {
	o.t.Helper()
	found, e := o.Store.FindSimilarFiles(o.t.Context(), query, limit)
	assert.NoError(o.t, e)

	return found
}
