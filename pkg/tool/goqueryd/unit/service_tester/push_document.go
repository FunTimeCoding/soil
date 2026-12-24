package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
)

func (o *Tester) PushDocument(
	x context.Context,
	collection string,
	path string,
	body string,
	metadata map[string][]string,
) string {
	o.t.Helper()
	result, e := o.Service().PushDocument(x, collection, path, body, metadata)
	assert.NoError(o.t, e)

	return result
}
