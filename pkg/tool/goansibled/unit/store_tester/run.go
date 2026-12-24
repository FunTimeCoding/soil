package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
)

func (o *Tester) Run() uint {
	o.t.Helper()
	r := run.Stub()
	assert.NoError(
		o.t,
		store.New(o.mapper, constant.RunsTable).Create(o.t.Context(), r),
	)

	return r.Identifier
}
