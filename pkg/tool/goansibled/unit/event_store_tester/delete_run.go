package event_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
)

func (o *Tester) DeleteRun(identifier uint) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.mapper.Table(constant.RunsTable).Delete(run.Stub(), identifier).Error,
	)
}
