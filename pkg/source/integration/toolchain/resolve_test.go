package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"go/ast"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPackagesDiscoversBuildTags(t *testing.T) {
	directory := t.TempDir()
	testutil.WriteModFile(t, directory, "testmodule")
	system_tester.New(t).Write(
		directory,
		"pkg/example/example.go",
		"package example\n\nfunc Hello() string { return \"hello\" }\n",
	)
	system_tester.New(t).Write(
		directory,
		"pkg/example/example_test.go",
		"//go:build ci\n\npackage example\n\nimport \"testing\"\n\nfunc TestHello(t *testing.T) { Hello() }\n",
	)
	l := option.New(directory, build_tag.Discover(os.DirFS(directory)))
	l.Strict = true
	result, _, e := resolve.Load(l, "./...")
	assert.FatalOnError(t, e)
	var found bool

	for _, p := range result {
		for _, file := range p.Syntax {
			path := p.Fset.File(file.Pos()).Name()

			if path != "" && len(file.Imports) > 0 {
				found = true
			}
		}
	}

	assert.True(t, found)
}

func TestLoadPackagesTagOnlyTestPackage(t *testing.T) {
	directory := t.TempDir()
	testutil.WriteModFile(t, directory, "testmodule")
	system_tester.New(t).Write(
		directory,
		"pkg/tagged/tagged_test.go",
		"//go:build ci\n\npackage tagged\n\nimport \"testing\"\n\nfunc TestTagged(t *testing.T) {}\n",
	)
	l := option.New(directory, build_tag.Discover(os.DirFS(directory)))
	l.Strict = true
	_, _, e := resolve.Load(l, "./...")
	assert.FatalOnError(t, e)
}

func TestLoadRecordsWhatItParsed(t *testing.T) {
	directory := t.TempDir()
	testutil.WriteModFile(t, directory, "testmodule")
	system_tester.New(t).Write(
		directory,
		"pkg/example/example.go",
		"package example\n\nfunc Hello() string { return \"hello\" }\n",
	)
	l := option.New(directory, nil)
	l.Source = load_source.New(nil)
	loaded, _, e := resolve.Load(l, "./...")
	assert.FatalOnError(t, e)
	system_tester.New(t).Write(
		directory,
		"pkg/example/example.go",
		"package example\n\nfunc Goodbye() string { return \"goodbye\" }\n",
	)
	path := filepath.Join(directory, "pkg", "example", "example.go")
	b, f := l.Source.Read(path)
	assert.FatalOnError(t, f)
	assert.String(
		t,
		"package example\n\nfunc Hello() string { return \"hello\" }\n",
		string(b),
	)
	assert.True(t, l.Source.Syntax(path) == loaded[0].Syntax[0])
	assert.String(
		t,
		"Hello",
		l.Source.Syntax(path).Decls[0].(*ast.FuncDecl).Name.Name,
	)
}
