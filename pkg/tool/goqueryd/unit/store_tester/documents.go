package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) Documents(collection string) []result.Search {
	o.t.Helper()
	found, e := o.ListDocuments(o.t.Context(), collection, nil, 0, 0, false)
	assert.NoError(o.t, e)

	return found
}
