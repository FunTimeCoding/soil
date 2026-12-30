package security_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"time"
)

func (o *Tester) SeedOpenRemediations(
	start time.Time,
	subjects ...string,
) {
	o.t.Helper()
	_, e := o.Store().PutOpenRemediations(o.t.Context(), subjects, start)
	assert.NoError(o.t, e)
}
