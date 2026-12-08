package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint/analyzer/testutil"
	"github.com/funtimecoding/soil/pkg/source/concurrent_write"
	"github.com/funtimecoding/soil/pkg/source/module_graph"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/vfs/layer"
	"github.com/funtimecoding/soil/pkg/vfs/unit/layer_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLayerReadsThroughParentToDisk(t *testing.T) {
	root := layer_tester.New(t).Module()
	base := layer.New(warm_forest.New(), root)
	base.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	child := layer.Over(base)
	assert.String(
		t,
		"package alfa\n\n",
		layer_tester.New(t).Content(child, filepath.Join(root, "alfa/alfa.go")),
	)
	assert.String(
		t,
		"package charlie\n",
		layer_tester.New(t).Content(
			child,
			filepath.Join(root, "charlie/charlie.go"),
		),
	)
	assert.Integer(t, 1, child.Writes())
}

func TestLayerMoveShowsFileOnlyAtTarget(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	from := filepath.Join(root, "alfa/bravo.go")
	to := filepath.Join(root, "alfa/foxtrot.go")
	l.Move(from, to)
	assert.String(
		t,
		"package alfa\n\nfunc Bravo() {}\n",
		layer_tester.New(t).Content(l, to),
	)
	assert.False(t, l.Exists(from))
}

func TestLayerOverlayStubsRemovedGoFile(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Move(
		filepath.Join(root, "alfa/bravo.go"),
		filepath.Join(root, "alfa/foxtrot.go"),
	)
	overlay := l.Overlay()
	assert.String(
		t,
		"//go:build ignore\n\npackage alfa\n",
		string(overlay[filepath.Join(root, "alfa/bravo.go")]),
	)
	assert.String(
		t,
		"package alfa\n\nfunc Bravo() {}\n",
		string(overlay[filepath.Join(root, "alfa/foxtrot.go")]),
	)
}

func TestLayerChangesListMoveOnceWithDestination(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	from := filepath.Join(root, "alfa/bravo.go")
	to := filepath.Join(root, "alfa/foxtrot.go")
	l.Move(from, to)
	changes := l.Changes()
	assert.Count(t, 1, changes)
	assert.String(t, from, changes[0].Path)
	assert.String(t, to, changes[0].Destination)
}

func TestLayerCommitWritesAndRemoves(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	from := filepath.Join(root, "alfa/bravo.go")
	to := filepath.Join(root, "alfa/foxtrot.go")
	l.Move(from, to)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.False(t, system.FileExists(from))
	assert.True(t, system.FileExists(to))
}

func TestLayerCommitRefusesConcurrentWriteWithoutGraph(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	charlie := filepath.Join(root, "charlie/charlie.go")
	l.BeforeCommit(
		func() {
			assert.FatalOnError(
				t,
				os.WriteFile(charlie, []byte("package charlie\n\n"), 0644),
			)
		},
	)
	refused, e := l.Commit(concurrent_write.Guard(l.Roots(), nil))
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{charlie}, refused)
	assert.String(
		t,
		"package alfa\n",
		testutil.ReadFile(t, filepath.Join(root, "alfa/alfa.go")),
	)
}

func TestLayerCommitPassesWriteOutsideReach(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	l.BeforeCommit(
		func() {
			assert.FatalOnError(
				t,
				os.WriteFile(
					filepath.Join(root, "charlie/charlie.go"),
					[]byte("package charlie\n\n"),
					0644,
				),
			)
		},
	)
	refused, e := l.Commit(
		concurrent_write.Guard(
			l.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(l.Trees(), root)
			},
		),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.String(
		t,
		"package alfa\n\n",
		testutil.ReadFile(t, filepath.Join(root, "alfa/alfa.go")),
	)
}

func TestLayerCommitRefusesWriteInImporter(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	delta := filepath.Join(root, "delta/delta.go")
	l.BeforeCommit(
		func() {
			assert.FatalOnError(
				t,
				os.WriteFile(
					delta,
					[]byte(
						"package delta\n\nimport \"example/alfa\"\n\nvar _ = alfa.Bravo\n\nvar Echo = 1\n",
					),
					0644,
				),
			)
		},
	)
	refused, e := l.Commit(
		concurrent_write.Guard(
			l.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(l.Trees(), root)
			},
		),
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{delta}, refused)
}

func TestLayerCommitRefusesStaleDocument(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	echo := filepath.Join(root, "doc/echo.md")
	l.Rewrite(echo, []byte("echo\n"), []byte("echo golf\n"))
	l.BeforeCommit(
		func() {
			assert.FatalOnError(
				t,
				os.WriteFile(echo, []byte("echo hotel\n"), 0644),
			)
		},
	)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{echo}, refused)
	assert.String(t, "echo hotel\n", testutil.ReadFile(t, echo))
}

func TestLayerMoveDirectoryCarriesEveryFile(t *testing.T) {
	root := layer_tester.New(t).Module()
	system_tester.New(t).Write(root, "alfa/note.md", "note\n")
	alfa := filepath.Join(root, "alfa")
	golf := filepath.Join(root, "golf")
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(alfa, "hotel.go"), []byte("package alfa\n"))
	l.Remove(filepath.Join(alfa, "alfa.go"))
	l.MoveDirectory(alfa, golf)
	assert.False(t, l.Exists(filepath.Join(golf, "alfa.go")))

	for _, name := range []string{"bravo.go", "note.md", "hotel.go"} {
		assert.True(t, l.Exists(filepath.Join(golf, name)))
		assert.False(t, l.Exists(filepath.Join(alfa, name)))
	}

	refused, e := l.Commit(
		concurrent_write.Guard(
			l.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(l.Trees(), root)
			},
		),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.String(
		t,
		"package alfa\n\nfunc Bravo() {}\n",
		testutil.ReadFile(t, filepath.Join(golf, "bravo.go")),
	)
	assert.String(
		t,
		"note\n",
		testutil.ReadFile(t, filepath.Join(golf, "note.md")),
	)
	assert.False(t, system.DirectoryExists(alfa))
}

func TestLayerCommitRefusesPackageStartingToImport(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	l.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	charlie := filepath.Join(root, "charlie/charlie.go")
	l.BeforeCommit(
		func() {
			assert.FatalOnError(
				t,
				os.WriteFile(
					charlie,
					[]byte(
						"package charlie\n\nimport \"example/alfa\"\n\nvar _ = alfa.Bravo\n",
					),
					0644,
				),
			)
		},
	)
	refused, e := l.Commit(
		concurrent_write.Guard(
			l.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(l.Trees(), root)
			},
		),
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{charlie}, refused)
}

func TestLayerCommitIgnoresChangeBeforeItWasMade(t *testing.T) {
	root := layer_tester.New(t).Module()
	f := warm_forest.New()
	f.Generation(root)
	system_tester.New(t).Write(
		root,
		"delta/delta.go",
		"package delta\n\nimport \"example/alfa\"\n\nvar _ = alfa.Bravo\n\nvar Echo = 1\n",
	)
	f.Refresh()
	l := layer.Over(layer.New(f, root))
	l.Write(filepath.Join(root, "alfa/alfa.go"), []byte("package alfa\n\n"))
	refused, e := l.Commit(
		concurrent_write.Guard(
			l.Roots(),
			func() []*module_graph.Graph {
				return module_graph.BuildEach(l.Trees(), root)
			},
		),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
}

func TestLayerReadsThroughForest(t *testing.T) {
	root := layer_tester.New(t).Module()
	f := warm_forest.New()
	l := layer.New(f, root)
	alfa := filepath.Join(root, "alfa/alfa.go")
	late := filepath.Join(root, "charlie/late.go")
	assert.String(t, "package alfa\n", layer_tester.New(t).Content(l, alfa))
	system_tester.New(t).Write(
		root,
		"alfa/alfa.go",
		"package alfa\n\nvar Echo = 1\n",
	)
	system_tester.New(t).Write(root, "charlie/late.go", "package charlie\n")
	assert.String(t, "package alfa\n", layer_tester.New(t).Content(l, alfa))
	assert.False(t, l.Exists(late))
	f.Refresh()
	refreshed := layer.New(f, root)
	assert.String(
		t,
		"package alfa\n\nvar Echo = 1\n",
		layer_tester.New(t).Content(refreshed, alfa),
	)
	assert.True(t, refreshed.Exists(late))
}

func TestLayerMoveDirectoryLeavesWhatForestDoesNotList(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	system_tester.New(t).Write(root, "alfa/late.go", "package alfa\n")
	golf := filepath.Join(root, "golf")
	l.MoveDirectory(filepath.Join(root, "alfa"), golf)
	assert.True(t, l.Exists(filepath.Join(golf, "alfa.go")))
	assert.False(t, l.Exists(filepath.Join(golf, "late.go")))
}

func TestLayerCommitGuardsTreeWithoutGo(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.jpg", "bravo")
	l := layer.New(warm_forest.New(), root)
	alfa := filepath.Join(root, "alfa.jpg")
	l.Move(alfa, filepath.Join(root, "charlie", "alfa.jpg"))
	l.BeforeCommit(
		func() {
			assert.FatalOnError(t, os.WriteFile(alfa, []byte("delta!"), 0644))
		},
	)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{alfa}, refused)
	assert.String(t, "delta!", testutil.ReadFile(t, alfa))
}

func TestLayerCommitRefusesChangeItsOwnReadSaw(t *testing.T) {
	root := t.TempDir()
	system_tester.New(t).Write(root, "alfa.txt", "bravo\n")
	l := layer.New(warm_forest.New(), root)
	system_tester.New(t).Write(root, "alfa.txt", "charlie delta\n")
	alfa := filepath.Join(root, "alfa.txt")
	l.Write(alfa, []byte("bravo echo\n"))
	assert.String(t, "charlie delta\n", string(l.Changes()[0].Original))
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{alfa}, refused)
	assert.String(t, "charlie delta\n", testutil.ReadFile(t, alfa))
}

func TestLayerCommitTrustsContentGuardOverStat(t *testing.T) {
	root := layer_tester.New(t).Module()
	l := layer.New(warm_forest.New(), root)
	echo := filepath.Join(root, "doc/echo.md")
	l.Rewrite(echo, []byte("echo\n"), []byte("echo golf\n"))
	l.BeforeCommit(
		func() {
			later := time.Now().Add(time.Hour)
			assert.FatalOnError(t, os.Chtimes(echo, later, later))
		},
	)
	refused, e := l.Commit()
	assert.FatalOnError(t, e)
	assert.Count(t, 0, refused)
	assert.String(t, "echo golf\n", testutil.ReadFile(t, echo))
}
