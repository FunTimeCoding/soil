package cache_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) Get(key string) int {
	o.t.Helper()
	result, e := o.cache.Get(key, o.build)
	assert.FatalOnError(o.t, e)

	return result
}
