package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (o *Tester) Raids() []record.Raid {
	o.t.Helper()
	assert.Count(o.t, 0, o.Service().GroupRaids(o.t.Context()))
	result, e := o.Service().Raids(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
