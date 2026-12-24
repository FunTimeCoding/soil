package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/status"
)

func (o *Tester) Status() *status.Status {
	o.t.Helper()
	result, e := o.Service().Status(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
