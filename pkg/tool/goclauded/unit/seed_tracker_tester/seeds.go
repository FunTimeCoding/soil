package seed_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (o *Tester) Seeds() []seed.Seed {
	o.t.Helper()
	result, e := o.Service.Seeds(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
