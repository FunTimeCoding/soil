package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source/unit/module_graph_tester"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBuiltReportsChangedAddedAndRemovedFiles(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "go.mod", "module example\n")
	system_tester.New(t).Write(root, "a.go", "package example\n")
	system_tester.New(t).Write(root, "gone.go", "package example\n")
	system_tester.New(t).Write(root, "same.go", "package example\n")
	assert.Strings(t, nil, module_graph_tester.New(t).Changed(root, func() {}))
	assert.Strings(
		t,
		[]string{
			filepath.Join(root, "a.go"),
			filepath.Join(root, "gone.go"),
			filepath.Join(root, "pkg/new.go"),
			filepath.Join(root, "same.go"),
		},
		module_graph_tester.New(t).Changed(
			root,
			func() {
				system_tester.New(t).Write(root, "a.go", "package other\n\n")
				system_tester.New(t).Write(root, "pkg/new.go", "package pkg\n")
				assert.FatalOnError(
					t,
					os.Remove(filepath.Join(root, "gone.go")),
				)
				later := time.Now().Add(time.Hour)
				assert.FatalOnError(
					t,
					os.Chtimes(filepath.Join(root, "same.go"), later, later),
				)
			},
		),
	)
}

func TestBuiltIgnoresWhatModuleDoesNotBuild(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "go.mod", "module example\n")
	assert.Strings(
		t,
		[]string{filepath.Join(root, "go.sum")},
		module_graph_tester.New(t).Changed(
			root,
			func() {
				system_tester.New(t).Write(root, "testdata/a.go", "package a\n")
				system_tester.New(t).Write(root, "_scratch/a.go", "package a\n")
				system_tester.New(t).Write(root, ".hidden/a.go", "package a\n")
				system_tester.New(t).Write(root, "vendor/a.go", "package a\n")
				system_tester.New(t).Write(
					root,
					"nested/go.mod",
					"module nested\n",
				)
				system_tester.New(t).Write(root, "nested/a.go", "package a\n")
				system_tester.New(t).Write(root, soil.ReadmeFile, "readme\n")
				system_tester.New(t).Write(root, "go.sum", "sum\n")
			},
		),
	)
}
