package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric/lifetime_cache"
	"sync/atomic"
	"testing"
)

type Tester struct {
	t       *testing.T
	Clock   *clock_tester.Clock
	cache   *lifetime_cache.Cache[int]
	builds  atomic.Int32
	failure error
	entered chan struct{}
	release chan struct{}
}
