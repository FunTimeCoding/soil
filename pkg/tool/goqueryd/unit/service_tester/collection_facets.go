package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) CollectionFacets(
	collection string,
	metadata map[string]string,
) []result.Facet {
	o.t.Helper()
	r, e := o.Service().CollectionFacets(o.t.Context(), collection, metadata)
	assert.NoError(o.t, e)

	return r
}
