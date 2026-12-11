package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/cache_tester"
	"sync"
	"testing"
	"time"
)

func TestCacheReusesWithinLifetime(t *testing.T) {
	o := cache_tester.New(t)
	assert.Integer(t, 1, o.Get("alfa"))
	o.Clock.Advance(59 * time.Second)
	assert.Integer(t, 1, o.Get("alfa"))
}

func TestCacheRebuildsAfterLifetime(t *testing.T) {
	o := cache_tester.New(t)
	assert.Integer(t, 1, o.Get("alfa"))
	o.Clock.Advance(time.Minute)
	assert.Integer(t, 2, o.Get("alfa"))
}

func TestCacheKeepsNoFailure(t *testing.T) {
	o := cache_tester.New(t)
	assert.FatalNotNil(t, o.GetFailure("alfa", errors.New("bravo")))
	assert.Integer(t, 1, o.Get("alfa"))
}

func TestCacheForgetsKeyNeverBuilt(t *testing.T) {
	o := cache_tester.New(t)
	assert.FatalNotNil(t, o.GetFailure("alfa", errors.New("bravo")))
	assert.Integer(t, 0, o.Size())
}

func TestCacheKeepsLastBuildThroughFailure(t *testing.T) {
	o := cache_tester.New(t)
	assert.Integer(t, 1, o.Get("alfa"))
	o.Clock.Advance(time.Minute)
	assert.FatalNotNil(t, o.GetFailure("alfa", errors.New("bravo")))
	assert.Integer(t, 1, o.Size())
}

func TestCacheKeysApart(t *testing.T) {
	o := cache_tester.New(t)
	assert.Integer(t, 1, o.Get("alfa"))
	assert.Integer(t, 2, o.Get("bravo"))
}

func TestCacheBuildsOnceForWaitingCallers(t *testing.T) {
	o := cache_tester.New(t)
	entered := o.Hold()
	var group sync.WaitGroup
	group.Go(func() { o.Get("alfa") })
	<-entered
	group.Go(func() { o.Get("alfa") })
	time.Sleep(constant.FixtureProbe)
	o.Release()
	group.Wait()
	assert.Integer(t, 1, o.Builds())
}
