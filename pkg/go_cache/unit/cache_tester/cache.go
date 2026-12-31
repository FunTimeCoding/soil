package cache_tester

import "github.com/funtimecoding/soil/pkg/go_cache"

func (t *Tester) Cache() *go_cache.Cache {
	return go_cache.New(
		t.Directory,
		t.Temporary,
		t.Processes,
	).WithClock(t.Clock.Now)
}
