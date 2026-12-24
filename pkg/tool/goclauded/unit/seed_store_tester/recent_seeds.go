package seed_store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (o *Tester) RecentSeeds() []seed.Seed {
	o.t.Helper()
	result, e := o.Store.RecentSeeds(o.t.Context())
	assert.NoError(o.t, e)

	return result
}
