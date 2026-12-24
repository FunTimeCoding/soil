package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) CollectionKeyFacets(
	collection string,
	key string,
) []result.Facet {
	o.t.Helper()
	r, e := o.Service().CollectionKeyFacets(o.t.Context(), collection, key)
	assert.NoError(o.t, e)

	return r
}
