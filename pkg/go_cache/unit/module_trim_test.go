package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/go_cache/module_cache"
	"github.com/funtimecoding/soil/pkg/go_cache/unit/module_tester"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestModuleTrimUnusedVersionRemoved(t *testing.T) {
	m := module_tester.New(t)
	m.Sum("example.com/bravo v1.1.0 h1:x=")
	old := m.Extracted("example.com/bravo@v1.0.0", 48*time.Hour)
	current := m.Extracted("example.com/bravo@v1.1.0", 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertGone(old)
	m.AssertPresent(current)
}

func TestModuleTrimFreshVersionKept(t *testing.T) {
	m := module_tester.New(t)
	fresh := m.Extracted("example.com/bravo@v1.2.0", time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(fresh)
}

func TestModuleTrimCapitalPathEscaped(t *testing.T) {
	m := module_tester.New(t)
	m.Sum("github.com/Charlie/delta v1.0.0 h1:x=")
	kept := m.Extracted("github.com/!charlie/delta@v1.0.0", 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(kept)
}

func TestModuleTrimDownloadsFollowSum(t *testing.T) {
	m := module_tester.New(t)
	m.Sum(
		"example.com/bravo v1.1.0 h1:x=",
		"example.com/bravo v1.1.0/go.mod h1:y=",
		"example.com/echo v2.0.0/go.mod h1:z=",
	)
	used := m.Download("example.com/bravo/@v/v1.1.0.zip", 48*time.Hour)
	unused := m.Download("example.com/bravo/@v/v1.0.0.zip", 48*time.Hour)
	unusedMod := m.Download("example.com/bravo/@v/v1.0.0.mod", 48*time.Hour)
	list := m.Download("example.com/bravo/@v/list", 48*time.Hour)
	modOnly := m.Download("example.com/echo/@v/v2.0.0.mod", 48*time.Hour)
	modOnlyMetadata := m.Download(
		"example.com/echo/@v/v2.0.0.info",
		48*time.Hour,
	)
	modOnlyZip := m.Download("example.com/echo/@v/v2.0.0.zip", 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(used)
	m.AssertGone(unused)
	m.AssertGone(unusedMod)
	m.AssertPresent(list)
	m.AssertPresent(modOnly)
	m.AssertPresent(modOnlyMetadata)
	m.AssertGone(modOnlyZip)
}

func TestModuleTrimSumDatabaseKept(t *testing.T) {
	m := module_tester.New(t)
	tile := m.Download("sumdb/sum.golang.org/tile/8/0/001", 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(tile)
}

func TestModuleTrimToolchainNamedByGoLineKept(t *testing.T) {
	m := module_tester.New(t)
	named := m.Extracted(m.Toolchain("1.27.5"), 48*time.Hour)
	older := m.Extracted(m.Toolchain("1.27.4"), 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(named)
	m.AssertGone(older)
}

func TestModuleTrimToolchainNamedByToolchainLineKept(t *testing.T) {
	m := module_tester.New(t)
	m.Mod("module example.com/alfa\n\ngo 1.27.0\n\ntoolchain go1.27.3\n")
	named := m.Extracted(m.Toolchain("1.27.3"), 48*time.Hour)
	assert.Count(t, 0, m.Cache().Trim(t.Context()))
	m.AssertPresent(named)
}

func TestModuleTrimRootWithoutSumRefused(t *testing.T) {
	m := module_tester.New(t)
	stale := m.Extracted("example.com/bravo@v1.0.0", 48*time.Hour)
	assert.NoError(t, os.Remove(filepath.Join(m.Root, goModConstant.SumFile)))
	assert.Count(t, 1, m.Cache().Trim(t.Context()))
	m.AssertPresent(stale)
}

func TestModuleTrimRootWithoutModRefused(t *testing.T) {
	m := module_tester.New(t)
	stale := m.Extracted("example.com/bravo@v1.0.0", 48*time.Hour)
	assert.NoError(t, os.Remove(filepath.Join(m.Root, goModConstant.ModFile)))
	assert.Count(t, 1, m.Cache().Trim(t.Context()))
	m.AssertPresent(stale)
}

func TestModuleTrimWithoutRootRefused(t *testing.T) {
	m := module_tester.New(t)
	stale := m.Extracted("example.com/bravo@v1.0.0", 48*time.Hour)
	failures := module_cache.New(m.Directory, nil).Trim(t.Context())
	assert.Count(t, 1, failures)
	assert.True(t, not_configured.Is(failures[0]))
	m.AssertPresent(stale)
}

func TestModuleTrimAgeOptionMovesCutoff(t *testing.T) {
	m := module_tester.New(t)
	recent := m.Extracted("example.com/bravo@v1.2.0", 3*time.Hour)
	assert.Count(t, 0, m.Cache().WithAge(time.Hour).Trim(t.Context()))
	m.AssertGone(recent)
}

func TestModuleTrimmedBytesCountRemovedVersion(t *testing.T) {
	m := module_tester.New(t)
	cache := m.Cache()
	assert.Integer(t, 0, cache.TrimmedBytes())
	m.Extracted("example.com/bravo@v1.0.0", 48*time.Hour)
	assert.Count(t, 0, cache.Trim(t.Context()))
	assert.True(t, cache.TrimmedBytes() > 0)
}
