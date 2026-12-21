package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric/lifetime_cache"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	c := clock_tester.New(timeConstant.ClockTesterStart)

	return &Tester{
		t:     t,
		Clock: c,
		cache: lifetime_cache.New[int](time.Minute, c.Now),
	}
}
