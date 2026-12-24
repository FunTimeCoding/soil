package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/module_graph_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/reference_tester"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"testing"
)

func TestNextAnswersLikeFreshWorkspace(t *testing.T) {
	directory := reference_tester.New(t).Module()
	store := t.TempDir()
	start := reference_tester.New(t).Target(directory, "Server", "Start")
	previous := index.New(store, warm_forest.New(), directory)
	before := previous.References().Locations(start)
	changed := module_graph_tester.New(t).Changed(
		directory,
		func() {
			system_tester.New(t).Write(
				directory,
				"bravo/use.go",
				"package bravo\n\nimport \"example/alfa\"\n\nfunc Use() int {\n\ts := alfa.NewServer()\n\ts.Start()\n\ts.Start()\n\tb := &alfa.Box[int]{}\n\n\treturn s.Port + b.Get()\n}\n",
			)
		},
	)
	next := index.Next(warm_forest.New(), previous, changed).References().Locations(
		start,
	)
	assert.Strings(
		t,
		index.New(t.TempDir(), warm_forest.New(), directory).References().Locations(
			start,
		),
		next,
	)
	assert.Integer(t, len(before)+1, len(next))
}

func TestNextCarriesFactsOfUnchangedPackages(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	var extracted, external int
	alfa := kind_tester.Counting("alfa", &extracted, &external)
	previous := index.New(
		store,
		warm_forest.New(),
		directory,
		index.WithKinds(alfa),
	)
	index.Facts[*string](previous, alfa)
	assert.Integer(t, 2, extracted)
	assert.NoError(t, os.RemoveAll(store))
	changed := module_graph_tester.New(t).Changed(
		directory,
		func() {
			system_tester.New(t).Write(
				directory,
				"two/two.go",
				"package two\n\nimport \"example/one\"\n\nfunc Two() string {\n\treturn one.One() + \"!\"\n}\n",
			)
		},
	)
	next := index.Next(warm_forest.New(), previous, changed)
	facts := index.Facts[*string](next, alfa)
	assert.Integer(t, 2, len(facts))
	assert.Integer(t, 3, extracted)
}
