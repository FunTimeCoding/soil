package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
)

func (o *Tester) LegacyRun(output string) uint {
	o.t.Helper()
	d := lite.New(logger.New(o.t.Context()), o.litePath)
	defer relational.CloseMapper(d)
	r := run.Stub()
	r.Output = output
	assert.NoError(
		o.t,
		store.New(d, constant.RunsTable).Create(o.t.Context(), r),
	)

	return r.Identifier
}
