package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/index_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"testing"
)

func TestUnitKeysHoldWhenUnrelatedPackageChanges(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	unit, closure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	system_tester.New(t).Write(
		directory,
		"delta/delta.go",
		"package delta\n\nfunc Delta() int {\n\treturn 5\n}\n\nfunc Hotel() {}\n",
	)
	newUnit, newClosure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	assert.String(t, unit, newUnit)
	assert.String(t, closure, newClosure)
}

func TestUnitKeyMovesWithTestFile(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	unit, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	system_tester.New(t).Write(
		directory,
		"alfa/alfa_test.go",
		"package alfa\n\nimport \"testing\"\n\nfunc TestAlfa(t *testing.T) {\n\tAlfa()\n}\n",
	)
	newUnit, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	assert.True(t, unit != newUnit)
}

func TestUnitKeyMovesWithImportedAPI(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	unit, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	system_tester.New(t).Write(
		directory,
		"bravo/bravo.go",
		"package bravo\n\nimport \"example/charlie\"\n\nfunc Bravo() int {\n\treturn charlie.Charlie()\n}\n\nfunc Echo() {}\n",
	)
	newUnit, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	assert.True(t, unit != newUnit)
}

func TestKeysHoldWhenBodyDeepInClosureChanges(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	unit, closure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	system_tester.New(t).Write(
		directory,
		"charlie/charlie.go",
		"package charlie\n\nfunc Charlie() int {\n\treturn 2\n}\n",
	)
	newUnit, newClosure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	assert.String(t, unit, newUnit)
	assert.String(t, closure, newClosure)
}

func TestOnlyClosureKeyMovesWithFactDeepInClosure(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	unit, closure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	system_tester.New(t).Write(
		directory,
		"charlie/charlie.go",
		"package charlie\n\nfunc Charlie() int {\n\treturn 1\n}\n\nfunc Echo() {}\n",
	)
	newUnit, newClosure := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		),
		declared,
	)
	assert.String(t, unit, newUnit)
	assert.True(t, closure != newClosure)
}

func TestClosureKeySameWhetherFactsFreshOrStored(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	listed := kind_tester.Listed("golf")
	_, fresh := index_tester.New(t).Keys(
		index.New(store, warm_forest.New(), directory, index.WithKinds(listed)),
		listed,
	)
	_, stored := index_tester.New(t).Keys(
		index.New(store, warm_forest.New(), directory, index.WithKinds(listed)),
		listed,
	)
	assert.String(t, fresh, stored)
}

func TestUnitKeyMovesWithExtractingBuild(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	store := t.TempDir()
	declared := kind_tester.Declared("golf")
	first, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		).WithFingerprint(
			"first",
		),
		declared,
	)
	second, _ := index_tester.New(t).Keys(
		index.New(
			store,
			warm_forest.New(),
			directory,
			index.WithKinds(declared),
		).WithFingerprint(
			"second",
		),
		declared,
	)
	assert.True(t, first != second)
}

func TestNoUnitKeysWhenImportDoesNotLoad(t *testing.T) {
	directory := index_tester.New(t).KeyedModule()
	system_tester.New(t).Write(
		directory,
		"bravo/bravo.go",
		"package bravo\n\nimport \"example/charlie\"\n\nfunc Bravo() int {\n\treturn charlie.Charlie(\n}\n",
	)
	declared := kind_tester.Declared("golf")
	w := index.New(
		t.TempDir(),
		warm_forest.New(),
		directory,
		index.WithKinds(declared),
	)
	_, okay := w.UnitKey("example/alfa")
	assert.False(t, okay)
	_, okay = w.ClosureKey("example/alfa", declared)
	assert.False(t, okay)
}
