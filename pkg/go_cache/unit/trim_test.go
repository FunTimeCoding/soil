package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/unit/cache_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTrimStaleCacheEntryRemoved(t *testing.T) {
	c := cache_tester.New(t)
	stale := c.Entry("ab", "ab01-a", 25*time.Hour+time.Minute)
	output := c.Entry("ab", "ab02-d", 48*time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertGone(stale)
	c.AssertGone(output)
}

func TestTrimRecentCacheEntryKept(t *testing.T) {
	c := cache_tester.New(t)
	fresh := c.Entry("ab", "ab01-a", time.Hour)
	margin := c.Entry("ab", "ab02-d", 24*time.Hour+30*time.Minute)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertPresent(fresh)
	c.AssertPresent(margin)
}

func TestTrimAgeOptionMovesCutoff(t *testing.T) {
	c := cache_tester.New(t)
	entry := c.Entry("ab", "ab01-a", 3*time.Hour)
	assert.Count(t, 0, c.Cache().WithAge(time.Hour).Trim(t.Context()))
	c.AssertGone(entry)
}

func TestTrimForeignCacheFileKept(t *testing.T) {
	c := cache_tester.New(t)
	foreign := c.Entry("ab", "ab01-x", 48*time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertPresent(foreign)
}

func TestTrimStaleExecutableFolderRemoved(t *testing.T) {
	c := cache_tester.New(t)
	executable := c.Executable("cd", "cd01-d", 48*time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertGone(executable)
}

func TestTrimWorkFolderOlderThanEveryGoProcessRemoved(t *testing.T) {
	c := cache_tester.New(t)
	c.Process(constant.ProcessName, 2*time.Hour)
	c.Process(constant.ProcessName, 30*time.Minute)
	orphan := c.Work("go-build101", 3*time.Hour)
	live := c.Work("go-build202", time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertGone(orphan)
	c.AssertPresent(live)
}

func TestTrimWorkFolderWithoutGoProcessRemoved(t *testing.T) {
	c := cache_tester.New(t)
	c.Process("gopls", 5*time.Hour)
	orphan := c.Work("go-build101", 3*time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertGone(orphan)
}

func TestTrimForeignTemporaryFolderKept(t *testing.T) {
	c := cache_tester.New(t)
	foreign := c.Work("other101", 48*time.Hour)
	assert.Count(t, 0, c.Cache().Trim(t.Context()))
	c.AssertPresent(foreign)
}

func TestTrimRemovalFailureReported(t *testing.T) {
	c := cache_tester.New(t)
	stale := c.Entry("ab", "ab01-a", 48*time.Hour)
	locked := filepath.Dir(stale)
	assert.NoError(t, os.Chmod(locked, 0o555))
	t.Cleanup(func() { assert.NoError(t, os.Chmod(locked, 0o755)) })
	assert.Count(t, 1, c.Cache().Trim(t.Context()))
	c.AssertPresent(stale)
}

func TestTrimmedBytesAddUp(t *testing.T) {
	c := cache_tester.New(t)
	cache := c.Cache()
	assert.Integer(t, 0, cache.TrimmedBytes())
	c.Entry("ab", "ab01-a", 48*time.Hour)
	assert.Count(t, 0, cache.Trim(t.Context()))
	assert.Integer(t, 6, cache.TrimmedBytes())
	c.Entry("ab", "ab02-a", 48*time.Hour)
	c.Entry("ab", "ab03-a", time.Hour)
	assert.Count(t, 0, cache.Trim(t.Context()))
	assert.Integer(t, 12, cache.TrimmedBytes())
}
