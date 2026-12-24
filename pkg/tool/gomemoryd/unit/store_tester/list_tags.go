package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
)

func (o *Tester) ListTags() []memory_record.TagCount {
	o.t.Helper()
	result, e := o.Store.ListTags(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
