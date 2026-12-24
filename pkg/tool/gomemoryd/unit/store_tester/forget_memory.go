package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"time"
)

func (o *Tester) ForgetMemory(
	identifier int64,
	source string,
) {
	o.t.Helper()
	assert.NoError(
		o.t,
		o.Store.ForgetMemory(o.t.Context(), identifier, source, time.Now()),
	)
}
