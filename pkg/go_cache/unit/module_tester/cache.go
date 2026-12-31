package module_tester

import "github.com/funtimecoding/soil/pkg/go_cache/module_cache"

func (t *Tester) Cache() *module_cache.Cache {
	return module_cache.New(t.Directory, []string{t.Root}).
		WithClock(t.Clock.Now)
}
