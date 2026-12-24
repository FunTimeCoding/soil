package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/index_tester"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"path/filepath"
	"testing"
)

func TestFactsKeyedByLoadedBytes(t *testing.T) {
	root := index_tester.New(t).KeyedModule()
	directory := t.TempDir()
	bravo := filepath.Join(root, "bravo", "bravo.go")
	original := "package bravo\n\nimport \"example/charlie\"\n\nfunc Bravo() int {\n\treturn charlie.Charlie()\n}\n"
	k := kind_tester.Rewriting(
		"rewriting",
		"example/charlie",
		bravo,
		join.Empty(original, "\nfunc Echo() int {\n\treturn 5\n}\n"),
	)
	first := index.New(directory, warm_forest.New(), root, index.WithKinds(k))
	assert.String(
		t,
		"Bravo:func() int Echo:func() int",
		*index.Facts[*string](first, k)["example/bravo"],
	)
	system_tester.New(t).Write(root, "bravo/bravo.go", original)
	quiet := kind_tester.Rewriting("rewriting", "", "", "")
	second := index.New(
		directory,
		warm_forest.New(),
		root,
		index.WithKinds(quiet),
	)
	assert.String(
		t,
		"Bravo:func() int",
		*index.Facts[*string](second, quiet)["example/bravo"],
	)
}

func TestFactsNotKeyedByFileRewrittenAfterLoad(t *testing.T) {
	root := index_tester.New(t).KeyedModule()
	directory := t.TempDir()
	k := kind_tester.Rewriting(
		"rewriting",
		"example/charlie",
		filepath.Join(root, "delta", "delta.go"),
		"package delta\n\nfunc Delta() int {\n\treturn 4\n}\n\nfunc Echo() int {\n\treturn 5\n}\n",
	)
	first := index.New(directory, warm_forest.New(), root, index.WithKinds(k))
	assert.String(
		t,
		"Delta:func() int",
		*index.Facts[*string](first, k)["example/delta"],
	)
	quiet := kind_tester.Rewriting("rewriting", "", "", "")
	second := index.New(
		directory,
		warm_forest.New(),
		root,
		index.WithKinds(quiet),
	)
	assert.String(
		t,
		"Delta:func() int Echo:func() int",
		*index.Facts[*string](second, quiet)["example/delta"],
	)
}

func TestFactsNotKeptWhenImportMovedBeforeLoad(t *testing.T) {
	root := t.TempDir()
	testutil.WriteModFile(t, root, "example")
	original := "package charlie\n\nfunc Charlie() int {\n\treturn 1\n}\n"
	system_tester.New(t).Write(root, "charlie/charlie.go", original)
	system_tester.New(t).Write(
		root,
		"bravo/bravo.go",
		"package bravo\n\nimport \"example/charlie\"\n\nvar Value = charlie.Charlie()\n",
	)
	directory := t.TempDir()
	k := kind_tester.Rewriting(
		"rewriting",
		"example/charlie",
		filepath.Join(root, "charlie", "charlie.go"),
		"package charlie\n\nfunc Charlie() string {\n\treturn \"delta\"\n}\n",
	)
	first := index.New(directory, warm_forest.New(), root, index.WithKinds(k))
	assert.String(
		t,
		"Value:string",
		*index.Facts[*string](first, k)["example/bravo"],
	)
	system_tester.New(t).Write(root, "charlie/charlie.go", original)
	quiet := kind_tester.Rewriting("rewriting", "", "", "")
	second := index.New(
		directory,
		warm_forest.New(),
		root,
		index.WithKinds(quiet),
	)
	assert.String(
		t,
		"Value:int",
		*index.Facts[*string](second, quiet)["example/bravo"],
	)
}

func TestImporterOfStoredPackageKept(t *testing.T) {
	root := index_tester.New(t).KeyedModule()
	directory := t.TempDir()
	var extracted, external int
	k := kind_tester.Counting("counting", &extracted, &external)
	index.Facts[*string](
		index.New(directory, warm_forest.New(), root, index.WithKinds(k)),
		k,
	)
	system_tester.New(t).Write(
		root,
		"bravo/bravo.go",
		"package bravo\n\nimport \"example/charlie\"\n\nfunc Bravo() int {\n\treturn charlie.Charlie() + 1\n}\n",
	)
	index.Facts[*string](
		index.New(directory, warm_forest.New(), root, index.WithKinds(k)),
		k,
	)
	before := extracted
	index.Facts[*string](
		index.New(directory, warm_forest.New(), root, index.WithKinds(k)),
		k,
	)
	assert.Integer(t, before, extracted)
}
