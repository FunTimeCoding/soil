package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"maps"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuildStopsAtNestedModule(t *testing.T) {
	root := t.TempDir()
	testutil.WriteModFile(t, root, "example.org/alfa")
	system_tester.New(t).Write(root, "bravo/bravo.go", "package bravo\n")
	system_tester.New(t).Write(
		root,
		"graft/charlie/charlie.go",
		"package charlie\n",
	)
	testutil.WriteModFile(
		t,
		filepath.Join(root, "graft", "charlie"),
		"example.org/charlie",
	)
	assert.Strings(
		t,
		[]string{"example.org/alfa/bravo"},
		slices.Sorted(
			maps.Keys(module_graph.Build(warm_forest.New(), root).Nodes),
		),
	)
}

func TestBuildHoldsRootPackage(t *testing.T) {
	root := t.TempDir()
	testutil.WriteModFile(t, root, "example.org/alfa")
	system_tester.New(t).Write(root, "alfa.go", "package alfa\n")
	system_tester.New(t).Write(root, "bravo/bravo.go", "package bravo\n")
	assert.Strings(
		t,
		[]string{"example.org/alfa", "example.org/alfa/bravo"},
		slices.Sorted(
			maps.Keys(module_graph.Build(warm_forest.New(), root).Nodes),
		),
	)
}

func TestBuildForestReadsTreeNotDisk(t *testing.T) {
	root := t.TempDir()
	testutil.WriteModFile(t, root, "example.org/alfa")
	system_tester.New(t).Write(root, "bravo/bravo.go", "package bravo\n")
	system_tester.New(t).Write(root, "charlie/charlie.go", "package charlie\n")
	f := warm_forest.New()
	_, e := f.Tree(root).ReadFile("bravo/bravo.go")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(
		root,
		"bravo/bravo.go",
		"package bravo\n\nimport _ \"example.org/alfa/charlie\"\n",
	)
	assert.Count(
		t,
		0,
		module_graph.Build(f, root).Nodes["example.org/alfa/bravo"].Imports,
	)
}
