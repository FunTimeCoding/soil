package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) CollectionFacets(
	collection string,
	metadata map[string]string,
	threshold int,
	keys ...string,
) []result.Facet {
	o.t.Helper()
	r, e := o.Store.CollectionFacets(
		o.t.Context(),
		collection,
		metadata,
		threshold,
		keys...)
	assert.NoError(o.t, e)

	return r
}
