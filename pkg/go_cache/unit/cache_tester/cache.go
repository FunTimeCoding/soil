package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/go_cache"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func (t *Tester) Cache() *go_cache.Cache {
	return go_cache.New(
		t.Directory,
		t.Temporary,
		t.Processes,
		logger.New(t.t.Context()),
	).WithClock(t.Clock.Now)
}
