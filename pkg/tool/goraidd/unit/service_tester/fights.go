package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (o *Tester) Fights() []fight.Fight {
	o.t.Helper()
	result, e := o.Service().Fights(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
