package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source/index/cache"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/module_graph_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"testing"
)

func TestCacheReusesUnchangedWorkspace(t *testing.T) {
	directory := kind_tester.New(t).Module()
	f := warm_forest.New()
	c := cache.New(t.TempDir(), f)
	first := c.Snapshot(directory)
	f.Refresh()
	assert.True(t, first == c.Snapshot(directory))
}

func TestCacheKeepsWorkspaceForWhatModuleDoesNotBuild(t *testing.T) {
	directory := kind_tester.New(t).Module()
	f := warm_forest.New()
	c := cache.New(t.TempDir(), f)
	first := c.Snapshot(directory)
	system_tester.New(t).Write(directory, soil.ReadmeFile, "# Module\n")
	system_tester.New(t).Write(directory, "testdata/fixture.go", "package x\n")
	system_tester.New(t).Write(directory, "nested/go.mod", "module nested\n")
	system_tester.New(t).Write(directory, "nested/inner.go", "package nested\n")
	f.Refresh()
	assert.True(t, first == c.Snapshot(directory))
}

func TestCacheRebuildsAfterEdit(t *testing.T) {
	directory := kind_tester.New(t).Module()
	f := warm_forest.New()
	c := cache.New(t.TempDir(), f)
	first := c.Snapshot(directory)
	system_tester.New(t).Write(
		directory,
		"two/more.go",
		"package two\n\nfunc More() string {\n\treturn \"more\"\n}\n",
	)
	assert.True(t, first == c.Snapshot(directory))
	f.Refresh()
	assert.False(t, first == c.Snapshot(directory))
}

func TestCacheRebuildsAfterModuleFileEdit(t *testing.T) {
	directory := kind_tester.New(t).Module()
	f := warm_forest.New()
	c := cache.New(t.TempDir(), f)
	first := c.Snapshot(directory)
	module := system_tester.New(t).Read(directory, "go.mod")
	system_tester.New(t).Write(
		directory,
		"go.mod",
		join.Empty(module, "\n// edited\n"),
	)
	f.Refresh()
	assert.False(t, first == c.Snapshot(directory))
}

func TestCacheRebuildsAfterEditInReplacedModule(t *testing.T) {
	library, user := module_graph_tester.New(t).Replaced()
	f := warm_forest.New()
	c := cache.New(t.TempDir(), f)
	first := c.Snapshot(user)
	f.Refresh()
	assert.True(t, first == c.Snapshot(user))
	system_tester.New(t).Write(
		library,
		"extra.go",
		"package lib\n\nfunc Extra() string {\n\treturn \"extra\"\n}\n",
	)
	f.Refresh()
	assert.False(t, first == c.Snapshot(user))
}
