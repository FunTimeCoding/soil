package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/lifetime_cache"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	c := clock_tester.New()

	return &Tester{
		t:     t,
		Clock: c,
		cache: lifetime_cache.New[int](time.Minute, c.Now),
	}
}
