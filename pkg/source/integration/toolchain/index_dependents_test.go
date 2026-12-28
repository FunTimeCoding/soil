package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/integration/reach_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"testing"
)

func TestDependentsReachThroughLibrary(t *testing.T) {
	directory := reach_tester.New(t).Module()
	listed := kind_tester.Listed("listed")
	s := index.New(
		t.TempDir(),
		warm_forest.New(),
		directory,
		index.WithKinds(listed),
	)
	index.Externals[*[]string](s, listed)
	assert.Strings(
		t,
		[]string{
			"example/direct",
			"example/indirect",
			"example/test",
			"example/user",
		},
		reach_tester.Paths(s.Dependents("os")),
	)
}

func TestDependentsUnknownLibraryImportsCountAsReaching(t *testing.T) {
	directory := reach_tester.New(t).Module()
	assert.Strings(
		t,
		[]string{
			"example/direct",
			"example/indirect",
			"example/test",
			"example/text",
			"example/user",
		},
		reach_tester.Paths(
			index.New(t.TempDir(), warm_forest.New(), directory).Dependents(
				"os",
			),
		),
	)
}

func TestDependentsOfCoveredPackageReadNoLibrary(t *testing.T) {
	directory := reach_tester.New(t).Module()
	s := index.New(t.TempDir(), warm_forest.New(), directory)
	assert.True(t, s.Covers("example/indirect"))
	assert.False(t, s.Covers("os"))
	assert.Strings(
		t,
		[]string{"example/indirect", "example/user"},
		reach_tester.Paths(s.Dependents("example/indirect")),
	)
}
