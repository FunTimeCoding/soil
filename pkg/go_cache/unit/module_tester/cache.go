package module_tester

import (
	"github.com/funtimecoding/soil/pkg/go_cache/module_cache"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func (t *Tester) Cache() *module_cache.Cache {
	return module_cache.New(
		t.Directory,
		[]string{t.Root},
		logger.New(t.t.Context()),
	).WithClock(t.Clock.Now)
}
