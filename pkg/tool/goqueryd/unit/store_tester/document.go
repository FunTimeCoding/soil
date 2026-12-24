package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (o *Tester) Document(reference string) *result.Document {
	o.t.Helper()
	d, found, e := o.FindDocument(o.t.Context(), reference)
	assert.NoError(o.t, e)

	if !found {
		o.t.Fatalf("document not found: %s", reference)
	}

	return d
}
